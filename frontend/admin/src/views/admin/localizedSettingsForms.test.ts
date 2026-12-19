import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createApp, nextTick, type App } from 'vue'
import i18n from '@/i18n'
import { adminAPI } from '@/api/admin'
import { useTelegramBotSettings } from '@/composables/useTelegramBotSettings'
import { orderEmailSceneKeys } from '@/utils/orderEmailTemplates'
import { normalizeFooterLinksForForm } from '@/utils/resellerSiteConfig'
import Notifications from './Notifications.vue'
import Settings from './Settings.vue'
import SettingsHomeAnnouncementTab from './components/SettingsHomeAnnouncementTab.vue'
import SettingsNavigationTab from './components/SettingsNavigationTab.vue'
import SettingsOrderEmailTemplateTab from './components/SettingsOrderEmailTemplateTab.vue'

vi.mock('@/api/admin', () => ({
  adminAPI: {
    getSettings: vi.fn(), updateSettings: vi.fn(),
    getSMTPSettings: vi.fn(), getCaptchaSettings: vi.fn(), getTelegramAuthSettings: vi.fn(),
    getGoogleAuthSettings: vi.fn(), getOrderEmailTemplateSettings: vi.fn(),
    getHomeAnnouncement: vi.fn(), updateHomeAnnouncement: vi.fn(),
    getNotificationCenterSettings: vi.fn(), listNotificationLogs: vi.fn(), updateNotificationCenterSettings: vi.fn(),
    updateOrderEmailTemplateSettings: vi.fn(),
    getTelegramBotSettings: vi.fn(), updateTelegramBotSettings: vi.fn(),
  },
}))
vi.mock('@/utils/notify', () => ({ notifyError: vi.fn(), notifySuccess: vi.fn() }))
vi.mock('vue-router', () => ({ RouterLink: 'a' }))
vi.mock('@/components/admin/MediaPicker.vue', () => ({ default: { render: () => null } }))
vi.mock('./components/SettingsSMTPTab.vue', () => ({ default: { render: () => null } }))
vi.mock('./components/SettingsCaptchaTab.vue', () => ({ default: { render: () => null } }))
vi.mock('./components/SettingsUpstreamSyncTab.vue', () => ({ default: { render: () => null } }))
vi.mock('@/components/ui/tabs', () => ({ Tabs: 'div', TabsList: 'div', TabsContent: 'div', TabsTrigger: 'button' }))
vi.mock('@/components/ui/radio-group', () => ({ RadioGroup: 'div', RadioGroupItem: 'span' }))
vi.mock('@/components/RichEditor.vue', async () => ({ default: (await import('@/components/ui/textarea')).Textarea }))
vi.mock('@/components/ui/select', () => ({
  Select: 'div', SelectTrigger: 'div', SelectValue: 'span', SelectContent: 'div', SelectItem: 'span',
}))

let app: App | undefined
let root: HTMLElement
const translations = { 'en-US': 'Help', 'zh-CN': '帮助', 'zh-TW': '幫助' }
const props = { currentLang: 'ru-RU', currentLangName: 'Русский' }
const response = (data: unknown) => ({ data: { data } })

beforeEach(() => {
  vi.resetAllMocks()
  root = document.createElement('div')
})

afterEach(() => {
  app?.unmount()
  app = undefined
})

async function edit(node: HTMLInputElement | HTMLTextAreaElement, text: string) {
  node.value = text
  node.dispatchEvent(new Event('input'))
  await nextTick()
}

function mountBot() {
  let settings!: ReturnType<typeof useTelegramBotSettings>
  app = createApp({ setup() {
    settings = useTelegramBotSettings()
    return () => null
  } })
  app.use(i18n).mount(root)
  return settings
}

async function mountSite() {
  for (const get of [adminAPI.getSMTPSettings, adminAPI.getCaptchaSettings, adminAPI.getTelegramAuthSettings,
    adminAPI.getGoogleAuthSettings, adminAPI.getOrderEmailTemplateSettings, adminAPI.getHomeAnnouncement]) {
    vi.mocked(get).mockResolvedValue(response({}))
  }
  app = createApp(Settings)
  app.use(i18n).mount(root)
  await nextTick()
  await vi.waitFor(() => expect(root.querySelector('button')!.disabled).toBe(false))
}

it('keeps the configured site languages, SEO, legal text and service translations on a Russian edit', async () => {
  const site = {
    languages: ['ru-RU', 'en-US', 'zh-CN', 'zh-TW'],
    brand: { site_description: translations }, seo: { title: translations },
    about: { services: { items: [translations] } }, legal: { terms: translations },
  }
  vi.mocked(adminAPI.getSettings).mockImplementation(async params => response(params?.key === 'site_config' ? site : {}))
  await mountSite()
  const placeholder = i18n.global.t('admin.settings.brand.siteDescriptionPlaceholder')
  await edit(root.querySelector<HTMLInputElement>(`input[placeholder="${placeholder}"]`)!, 'Помощь')
  root.querySelector('button')!.click()
  await vi.waitFor(() => expect(adminAPI.updateSettings).toHaveBeenCalledWith(expect.objectContaining({ key: 'site_config' })))
  const payload = vi.mocked(adminAPI.updateSettings).mock.calls.find(([item]) => item.key === 'site_config')![0]
  expect(payload.value).toMatchObject({
    ...site, brand: { site_description: { ...translations, 'ru-RU': 'Помощь' } },
  })
})

it('does not overwrite site translations when the site configuration failed to load', async () => {
  vi.mocked(adminAPI.getSettings).mockRejectedValue(new Error('offline'))
  await mountSite()
  root.querySelector('button')!.click()
  await nextTick()
  expect(adminAPI.updateSettings).not.toHaveBeenCalled()
})

it('preserves the configured bot language and translations in other bot sections', async () => {
  vi.mocked(adminAPI.getTelegramBotSettings).mockResolvedValue(response({
    default_locale: 'zh-TW', basic: { description: translations },
    help: { items: [{ key: 'help', title: translations }] },
    menu: { items: [{ key: 'support', label: translations }] },
  }))
  const settings = mountBot()
  await settings.fetchConfig()
  expect(settings.currentLang.value).toBe('ru-RU')
  settings.form.value.basic.description['ru-RU'] = 'Помощь'
  await settings.saveConfig()
  expect(adminAPI.updateTelegramBotSettings).toHaveBeenCalledWith(expect.objectContaining({
    default_locale: 'zh-TW',
    basic: expect.objectContaining({ description: { ...translations, 'ru-RU': 'Помощь' } }),
    help: expect.objectContaining({ items: [expect.objectContaining({ title: expect.objectContaining(translations) })] }),
    menu: { items: [expect.objectContaining({ label: expect.objectContaining(translations) })] },
  }))
})

it('does not replace bot translations with defaults after a failed load', async () => {
  vi.mocked(adminAPI.getTelegramBotSettings).mockRejectedValue(new Error('offline'))
  const settings = mountBot()
  await settings.fetchConfig()
  await settings.saveConfig()
  expect(adminAPI.updateTelegramBotSettings).not.toHaveBeenCalled()
})

it.each([
  [SettingsHomeAnnouncementTab, adminAPI.getHomeAnnouncement, adminAPI.updateHomeAnnouncement],
  [SettingsNavigationTab, adminAPI.getSettings, adminAPI.updateSettings],
] as const)('prevents overwriting localized content while loading or after failure (%#)', async (view, get, update) => {
  vi.mocked(get).mockRejectedValue(new Error('offline'))
  app = createApp(view, props)
  const tab = app.use(i18n).mount(root) as unknown as { save(): Promise<void> }
  await tab.save()
  await nextTick()
  await tab.save()
  expect(update).not.toHaveBeenCalled()
})

it('retains navigation labels for all three previously supported languages', async () => {
  vi.mocked(adminAPI.getSettings).mockResolvedValue(response({
    custom_items: [{ id: 42, title: translations, url: '/help' }],
  }))
  app = createApp(SettingsNavigationTab, props)
  const tab = app.use(i18n).mount(root) as unknown as { save(): Promise<void> }
  await nextTick()
  await nextTick()
  await edit(root.querySelector<HTMLInputElement>(`input[placeholder="${i18n.global.t('admin.settings.navigation.custom.fields.title')}"]`)!, 'Справка')
  await tab.save()
  expect(vi.mocked(adminAPI.updateSettings).mock.calls[0]![0]).toMatchObject({
    key: 'nav_config', value: { custom_items: [{ id: 42, title: { ...translations, 'ru-RU': 'Справка' } }] },
  })
})

it('patches only edited email translations including a deliberately cleared guest tip', async () => {
  const templates = Object.fromEntries(orderEmailSceneKeys.map(key => [key, {
    'en-US': { subject: 'Receipt', body: 'Thanks' }, 'ru-RU': { subject: 'Заказ', body: 'Спасибо' },
  }]))
  const data = { templates, guest_tip: { ...translations, 'ru-RU': 'Подсказка' } }
  app = createApp(SettingsOrderEmailTemplateTab, { ...props, data })
  const tab = app.use(i18n).mount(root) as unknown as { save(): Promise<void> }
  await edit(root.querySelector('input')!, 'Чек')
  await edit(root.querySelectorAll('textarea')[1]!, '')
  await tab.save()
  expect(adminAPI.updateOrderEmailTemplateSettings).toHaveBeenCalledWith({
    templates: { default: { 'ru-RU': { subject: 'Чек', body: 'Спасибо' } } }, guest_tip: { 'ru-RU': '' },
  })
})

it('does not submit unchanged or missing alert translations when adding a Russian title', async () => {
  vi.mocked(adminAPI.getNotificationCenterSettings).mockResolvedValue(response(null)).mockResolvedValueOnce(response({
    default_locale: 'en-US', templates: { wallet_recharge_success: { 'en-US': { title: 'Paid', body: 'Details' } } },
  }))
  vi.mocked(adminAPI.listNotificationLogs).mockResolvedValue(response([]))
  app = createApp(Notifications)
  app.use(i18n).mount(root)
  await nextTick()
  await nextTick()
  await nextTick()
  await edit(root.querySelector<HTMLInputElement>(`input[placeholder="${i18n.global.t('admin.settings.notification.templates.titlePlaceholder')}"]`)!, 'Оплачено')
  const save = Array.from(root.querySelectorAll('button')).find(item => item.textContent?.trim() === i18n.global.t('admin.settings.actions.save'))
  save!.click()
  await nextTick()
  const payload = vi.mocked(adminAPI.updateNotificationCenterSettings).mock.calls[0]![0]
  expect(payload.default_locale).toBe('en-US')
  expect(payload.templates).toEqual({ wallet_recharge_success: { 'ru-RU': { title: 'Оплачено' } } })
})

it('keeps reseller footer translations separate from the API response', () => {
  const [link] = normalizeFooterLinksForForm([{ name: translations, url: '/help' }])
  link!.name['ru-RU'] = 'Помощь'
  expect(link!.name).toEqual({ ...translations, 'ru-RU': 'Помощь' })
  expect(translations).not.toHaveProperty('ru-RU')
})
