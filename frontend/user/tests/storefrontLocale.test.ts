import assert from 'node:assert/strict'
import { fileURLToPath } from 'node:url'
import test from 'node:test'
import { createHead } from '@unhead/vue/server'
import vue from '@vitejs/plugin-vue'
import DOMPurify from 'dompurify'
import { createPinia } from 'pinia'
import { createServer } from 'vite'
import { createRenderer, nextTick, ref, ssrContextKey } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'

function replaceProperty(target: object, key: string, value: unknown) {
  const original = Object.getOwnPropertyDescriptor(target, key)
  Object.defineProperty(target, key, { value, configurable: true })
  return () => {
    if (original) Object.defineProperty(target, key, original)
    else Reflect.deleteProperty(target, key)
  }
}

// Use Vite's in-memory module loader for .vue, JSON chunks and import.meta.env.
// No browser, HTTP listener, application build or real API requests.
test('storefront language across Vue, Pinia and the API', async (t) => {
  const server = await createServer({
    configFile: false,
    envFile: false,
    root: fileURLToPath(new URL('../', import.meta.url)),
    resolve: { alias: { '@': fileURLToPath(new URL('../src', import.meta.url)) } },
    plugins: [vue()],
    server: { middlewareMode: true, watch: null, hmr: false, ws: false },
    optimizeDeps: { noDiscovery: true },
  })
  t.after(() => server.close())

  const saved = new Map<string, string>()
  const storage = {
    getItem: (key: string) => saved.get(key) ?? null,
    setItem: (key: string, value: string) => saved.set(key, value),
    removeItem: (key: string) => saved.delete(key),
  }
  t.after(replaceProperty(globalThis, 'localStorage', storage))
  t.after(replaceProperty(globalThis, 'document', { documentElement: { classList: { toggle() {} } } }))
  // DOMPurify has no DOM in Node. Check that the chosen content still goes through it.
  t.after(replaceProperty(DOMPurify, 'sanitize', (html: string) => `sanitized(${html})`))

  const load = (name: string) => server.ssrLoadModule('/src/' + name)
  const { default: i18n, setI18nLocale } = await load('i18n/index.ts')
  const { useAppStore } = await load('stores/app.ts')
  const { useUserProfileStore } = await load('stores/userProfile.ts')
  const { userAuthAPI } = await load('api/auth.ts')
  const { useLegal } = await load('composables/useLegal.ts')
  const { useLocalized } = await load('composables/useProduct.ts')
  const { default: ProfilePanel } = await load('views/personal/ProfilePanel.vue')

  const head = createHead()
  const pinia = createPinia()
  const page = ref('terms')
  let legal: ReturnType<typeof useLegal>
  let localized: ReturnType<typeof useLocalized>
  let form: ReturnType<typeof ProfilePanel.setup>
  // Mount setup with a null render function so client-side watchers stay active.
  const { createApp } = createRenderer<object, object>({
    createComment: () => ({}), createElement: () => ({}), createText: () => ({}),
    insert() {}, remove() {}, patchProp() {}, setText() {}, setElementText() {},
    parentNode: () => null, nextSibling: () => null,
  })
  const app = createApp({
    setup() {
      const store = useAppStore()
      store.config = {
        brand: { site_name: 'Brand' },
        seo: { title: { 'en-US': 'Shop' }, description: { 'zh-CN': '介绍' } },
        legal: { terms: { 'zh-CN': '条款' }, privacy: { 'en-US': 'Privacy', 'ru-RU': 'Политика' } },
      }
      useUserProfileStore().profile = { nickname: 'Alice', locale: 'zh-CN' }
      legal = useLegal(() => page.value)
      localized = useLocalized()
      form = ProfilePanel.setup({}, { expose() {} })
      return () => null
    },
  })
  app.use(pinia).use(i18n).use(head).use(createRouter({ history: createMemoryHistory(), routes: [] }))
  app.provide(ssrContextKey, {})
  app.mount({})
  t.after(() => app.unmount())
  const store = useAppStore(pinia)
  const profile = useUserProfileStore(pinia)

  await t.test('missing legal and SEO translations use available store content', async () => {
    assert.equal(legal.content.value, 'sanitized(条款)')
    page.value = 'privacy'
    assert.equal(legal.content.value, 'sanitized(Политика)')
    const tags = await head.resolveTags()
    const meta = (key: string) => tags.find(tag => tag.props.property === key)?.props.content
    assert.equal(meta('og:site_name'), 'Shop')
    assert.equal(meta('og:description'), '介绍')
  })

  await t.test('only the latest language loads into the UI, catalogue and auth requests', async (t) => {
    assert.equal(store.locale, 'ru-RU')
    const previous = setI18nLocale('zh-TW')
    await store.setLocale('en-US')
    assert.equal(await previous, false)
    await store.setLocale('invalid')
    assert.equal(store.locale, 'en-US')
    assert.equal(i18n.global.t('nav.home'), 'Home')
    assert.equal(saved.get('locale'), 'en-US')
    assert.equal(localized.getLocalizedText({ 'ru-RU': 'Товар', 'en-US': 'Item' }), 'Item')
    page.value = 'privacy'
    assert.equal(legal.content.value, 'sanitized(Privacy)')
    const request = t.mock.method(globalThis, 'fetch', async () => Response.json({ status_code: 0 }))
    await userAuthAPI.telegramMiniAppLogin({ init_data: 'sample' })
    await userAuthAPI.register({})
    const headers = request.mock.calls.map(call => new Headers(call.arguments[1]?.headers).get('X-Lang'))
    assert.deepEqual(headers, ['en-US', 'en-US'])
  })

  await t.test('a failed language load keeps the active locale and saved preference', async (t) => {
    await store.setLocale('ru-RU')
    t.mock.method(console, 'error', () => {})
    t.mock.method(i18n.global, 'setLocaleMessage', () => { throw new Error('unavailable') })
    await store.setLocale('zh-CN')
    assert.equal(store.locale, 'ru-RU')
    assert.equal(saved.get('locale'), 'ru-RU')
  })

  await t.test('editing a nickname preserves the storefront language and an explicit choice switches it', async (t) => {
    await store.setLocale('ru-RU')
    const request = t.mock.method(globalThis, 'fetch', async (_url: string, options: RequestInit) => Response.json({
      status_code: 0, data: { ...profile.profile, ...JSON.parse(String(options.body)) },
    }))
    form.profileForm.nickname = 'Bob'
    await form.handleSaveProfile()
    assert.equal(profile.profile.nickname, 'Bob')
    assert.equal(profile.profile.locale, 'zh-CN')
    assert.equal(store.locale, 'ru-RU')
    assert.equal(saved.get('locale'), 'ru-RU')
    form.profileForm.locale = 'zh-TW'
    await form.handleSaveProfile()
    assert.equal(profile.profile.locale, 'zh-TW')
    assert.equal(store.locale, 'zh-TW')
    assert.equal(saved.get('locale'), 'zh-TW')
    assert.equal(request.mock.callCount(), 2)
    profile.profile = { nickname: 'Bob', locale: 'legacy' }
    await nextTick()
    assert.equal(form.profileForm.locale, 'zh-TW')
    await form.handleSaveProfile()
    assert.equal(profile.profile.locale, 'legacy')
  })

  await t.test('a later menu choice wins even while its language pack is loading', async (t) => {
    await store.setLocale('ru-RU')
    profile.profile = { nickname: 'Alice', locale: 'ru-RU' }
    await nextTick()
    t.mock.method(globalThis, 'fetch', async () => Response.json({
      status_code: 0, data: { nickname: 'Alice', locale: 'en-US' },
    }))
    form.profileForm.locale = 'en-US'
    const update = form.handleSaveProfile()
    await Promise.all([update, store.setLocale('zh-CN')])
    assert.equal(profile.profile.locale, 'en-US')
    assert.equal(store.locale, 'zh-CN')
    assert.equal(saved.get('locale'), 'zh-CN')
  })
})
