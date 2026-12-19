import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, reactive, type App } from 'vue'
import i18n from '@/i18n'
import { adminAPI } from '@/api/admin'
import { notifyError } from '@/utils/notify'
import { confirmAction } from '@/utils/confirm'
import { formatSkuSpecValues } from '@/utils/sku'
import ProductEditModal from './components/ProductEditModal.vue'
import Categories from './Categories.vue'
import PostCategories from './PostCategories.vue'
import Posts from './Posts.vue'
import Banners from './Banners.vue'

vi.mock('@/api/admin', () => ({
  adminAPI: {
    getPaymentChannels: vi.fn(), getProduct: vi.fn(), updateProduct: vi.fn(), createProduct: vi.fn(),
    getCategories: vi.fn(), updateCategory: vi.fn(), getPostCategories: vi.fn(), updatePostCategory: vi.fn(),
    getPosts: vi.fn(), updatePost: vi.fn(), getBanners: vi.fn(), updateBanner: vi.fn(),
  },
}))
vi.mock('@/utils/notify', () => ({ notifyError: vi.fn(), notifySuccess: vi.fn() }))
vi.mock('@/utils/confirm', () => ({ confirmAction: vi.fn() }))
vi.mock('vue-router', () => ({ useRoute: () => ({ query: {}, params: { type: 'notice' } }), useRouter: () => ({}) }))
vi.mock('@/components/admin/MediaPicker.vue', () => ({ default: { render: () => null } }))
vi.mock('@/components/RichEditor.vue', async () => ({ default: (await import('@/components/ui/textarea')).Textarea }))
vi.mock('@/components/ui/dialog', () => ({
  Dialog: 'div', DialogScrollContent: 'div', DialogHeader: 'div', DialogTitle: 'h2', DialogDescription: 'p',
}))
vi.mock('@/components/ui/select', () => ({
  Select: 'div', SelectTrigger: 'div', SelectValue: 'span', SelectContent: 'div', SelectItem: 'span',
}))

const category = {
  id: 1, parent_id: 0, slug: 'license', name: { 'zh-TW': '授權' },
  sort_order: 0, icon: '', is_active: true, created_at: '',
}
const product = {
  id: 7, category_id: 1, slug: 'plan', price_amount: 10, fulfillment_type: 'manual',
  title: { 'en-US': 'Plan', 'zh-CN': '套餐', 'zh-TW': '方案' },
  description: { 'zh-TW': '簡介' }, content: { 'en-US': '<p>Details</p>' },
  instructions: { 'zh-CN': '<p>说明</p>' },
  seo_meta: { keywords: '关键词', description: { 'en-US': 'Description' }, title: { 'zh-TW': '標題' } },
  manual_form_schema: { fields: [{
    key: 'email', type: 'email', label: { 'en-US': 'Email' }, placeholder: { 'zh-TW': '信箱' },
  }] },
  skus: [{ id: 2, sku_code: 'PRO', price_amount: 10, manual_stock_total: 5, spec_values: { 'en-US': 'Pro', 'zh-CN': '专业' } }],
}
const response = (data: unknown) => ({ data: { data } })
let app: App
let root: HTMLElement

beforeEach(() => {
  vi.resetAllMocks()
  root = document.createElement('div')
  vi.mocked(adminAPI.getPaymentChannels).mockResolvedValue(response([]))
  vi.mocked(adminAPI.getProduct).mockResolvedValue(response(product))
})

afterEach(() => {
  app?.unmount()
  sessionStorage.clear()
  vi.useRealTimers()
})

async function openProduct(initiallyOpen = false) {
  const props = reactive({ modelValue: initiallyOpen, productId: 7 })
  app = createApp(() => h(ProductEditModal, {
    ...props, categories: [category], siteCurrency: 'USD',
    supportedLocales: ['ru-RU', 'en-US', 'zh-CN', 'zh-TW'],
  }))
  app.use(i18n).mount(root)
  props.modelValue = true
  await nextTick()
  await nextTick()
  return props
}

function field(key: string) {
  return root.querySelector<HTMLInputElement>(`[placeholder="${i18n.global.t('admin.products.form.' + key + 'Placeholder')}"]`)!
}

async function fill(input: HTMLInputElement, text: string) {
  input.value = text
  input.dispatchEvent(new Event('input', { bubbles: true }))
  await nextTick()
}

async function click(key: string) {
  const label = i18n.global.t(key)
  const button = Array.from(root.querySelectorAll('button')).find(item => item.textContent?.trim() === label)
  expect(button).toBeDefined()
  button!.click()
  await nextTick()
}

async function submit() {
  root.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
  await nextTick()
}

it('loads an already open product on its first populated language without copying text into Russian', async () => {
  await openProduct(true)
  expect(adminAPI.getProduct).toHaveBeenCalledExactlyOnceWith(7)
  expect(field('title').value).toBe('Plan')
  expect(field('content').value).toBe('<p>Details</p>')
  await click('admin.common.ruRU')
  expect(field('title').value).toBe('')
  expect(field('skuSpec').value).toBe('')
  await submit()
  expect(adminAPI.updateProduct).toHaveBeenCalledWith(7, expect.objectContaining({ title: expect.objectContaining(product.title) }))
})

it('keeps legacy SEO, SKU and manual form translations when adding Russian to an existing product', async () => {
  await openProduct()
  await click('admin.common.ruRU')
  expect(field('seoMetaKeywords').value).toBe('')
  await fill(field('title'), 'Тариф')
  await fill(field('content'), '<p>Описание</p>')
  await fill(field('seoMetaKeywords'), 'ключи')
  await fill(field('skuSpec'), 'Профи')
  await fill(field('manualFormFieldLabel'), 'Почта')
  await click('admin.common.zhCN')
  expect(field('seoMetaKeywords').value).toBe('关键词')
  expect(field('skuSpec').value).toBe('专业')
  await click('admin.common.ruRU')
  expect(field('content').value).toBe('<p>Описание</p>')
  await submit()
  const payload = vi.mocked(adminAPI.updateProduct).mock.calls[0]![1]
  expect(payload).toMatchObject({
    title: { ...product.title, 'ru-RU': 'Тариф' }, content: { ...product.content, 'ru-RU': '<p>Описание</p>' },
    description: product.description, instructions: product.instructions,
    seo_meta: { ...product.seo_meta, keywords: { 'zh-CN': '关键词', 'ru-RU': 'ключи' } },
    skus: [{ id: 2, spec_values: { 'ru-RU': 'Профи', 'zh-CN': '专业', 'en-US': 'Pro' } }],
    manual_form_schema: { fields: [{ label: { 'ru-RU': 'Почта', 'en-US': 'Email' }, placeholder: { 'zh-TW': '信箱' } }] },
  })
  expect(payload.skus?.[0]?.manual_stock_total).toBeUndefined()
})

it('preserves structured SKU attributes on save even when the variant is read-only', async () => {
  const spec_values = { Color: { 'ru-RU': 'Белый', 'en-US': 'White' }, sizes: ['S', 'M'], count: 2 }
  vi.mocked(adminAPI.getProduct).mockResolvedValue(response({
    ...product, is_mapped: true, skus: [{ ...product.skus[0], spec_values }],
  }))
  await openProduct()
  await submit()
  expect(vi.mocked(adminAPI.updateProduct).mock.calls[0]![1].skus?.[0]?.spec_values).toEqual(spec_values)
})

it('edits only the Russian variant name and displays it alongside imported attributes', async () => {
  const spec = { ...product.skus[0]!.spec_values, Color: { 'ru-RU': 'Белый', 'en-US': 'White' } }
  vi.mocked(adminAPI.getProduct).mockResolvedValue(response({
    ...product, title: { ...product.title, 'ru-RU': 'Тариф' }, skus: [{ ...product.skus[0], spec_values: spec }],
  }))
  await openProduct()
  expect(field('title').value).toBe('Тариф')
  await fill(field('skuSpec'), 'Профи')
  await submit()
  const saved = vi.mocked(adminAPI.updateProduct).mock.calls[0]![1].skus?.[0]?.spec_values
  expect(saved).toEqual({ ...spec, 'ru-RU': 'Профи' })
  expect(formatSkuSpecValues(saved, 'ru-RU')).toBe('Профи / Color: Белый')
  expect(formatSkuSpecValues(saved, 'en-US')).toBe('Pro / Color: White')
})

it('rejects empty names and keeps a single DEFAULT SKU out of the variant editor', async () => {
  vi.mocked(adminAPI.getProduct).mockResolvedValue(response({
    ...product, title: { 'ru-RU': '  ' }, skus: [{ ...product.skus[0], sku_code: 'DEFAULT' }],
  }))
  await openProduct()
  expect(field('skuSpec')).toBeNull()
  await submit()
  expect(notifyError).toHaveBeenCalledWith(i18n.global.t('admin.forms.nameRequired'))
  expect(adminAPI.updateProduct).not.toHaveBeenCalled()
  await fill(field('title'), 'Тариф')
  await submit()
  expect(vi.mocked(adminAPI.updateProduct).mock.calls[0]![1]).toMatchObject({ skus: [], title: { 'ru-RU': 'Тариф' } })
})

it('does not submit or draft the previous product during a slow or failed load', async () => {
  vi.useFakeTimers()
  const props = await openProduct()
  await fill(field('title'), 'Edited')
  let reject!: (error: unknown) => void
  vi.mocked(adminAPI.getProduct).mockReturnValueOnce(new Promise((_, fail) => { reject = fail }))
  props.productId = 8
  await nextTick()
  await submit()
  vi.advanceTimersByTime(1000)
  expect(sessionStorage.getItem('admin-form-draft:product-8')).toBeNull()
  expect(adminAPI.updateProduct).not.toHaveBeenCalled()
  reject({ __notified: true })
  await nextTick()
  await submit()
  expect(adminAPI.updateProduct).not.toHaveBeenCalled()
  expect(notifyError).not.toHaveBeenCalled()
})

it('keeps a draft while confirmation is pending and preserves languages missing from the draft', async () => {
  vi.useFakeTimers()
  sessionStorage.setItem('admin-form-draft:product-7', JSON.stringify({ id: 7, title: { 'zh-CN': '草稿' } }))
  let restore!: (value: boolean) => void
  vi.mocked(confirmAction).mockReturnValueOnce(new Promise(resolve => { restore = resolve }))
  await openProduct()
  vi.advanceTimersByTime(1000)
  restore(true)
  await nextTick()
  await nextTick()
  await submit()
  expect(vi.mocked(adminAPI.updateProduct).mock.calls[0]![1].title).toMatchObject({ ...product.title, 'zh-CN': '草稿' })
})

it.each([
  [Categories, adminAPI.getCategories, adminAPI.updateCategory],
  [PostCategories, adminAPI.getPostCategories, adminAPI.updatePostCategory],
] as const)('edits a legacy category in its own language and adds a separate Russian name (%#)', async (view, get, update) => {
  vi.mocked(get).mockResolvedValue(response([category]))
  app = createApp(view)
  app.use(i18n).mount(root)
  await nextTick()
  await nextTick()
  await click('admin.categories.actions.edit')
  const input = root.querySelector<HTMLInputElement>('form input')!
  expect(input.value).toBe('授權')
  await click('admin.common.ruRU')
  expect(input.value).toBe('')
  await fill(input, 'Лицензия')
  await submit()
  expect(update).toHaveBeenCalledWith(1, expect.objectContaining({
    name: expect.objectContaining({ 'ru-RU': 'Лицензия', 'zh-TW': '授權' }),
  }))
})

it('restores an older post draft without erasing the new Russian translation', async () => {
  vi.useFakeTimers()
  const title = { 'ru-RU': 'Новости', 'zh-CN': '新闻' }
  vi.mocked(adminAPI.getPosts).mockResolvedValue(response([{ id: 5, slug: 'news', type: 'notice', title }]))
  vi.mocked(adminAPI.getPostCategories).mockResolvedValue(response([]))
  sessionStorage.setItem('admin-form-draft:post-5', JSON.stringify({ id: 5, title: { 'zh-CN': '消息' } }))
  let restore!: (value: boolean) => void
  vi.mocked(confirmAction).mockReturnValueOnce(new Promise(resolve => { restore = resolve }))
  app = createApp(Posts)
  app.use(i18n).mount(root)
  await nextTick()
  await nextTick()
  root.querySelector<HTMLButtonElement>('tbody td:last-child button')!.click()
  await nextTick()
  vi.advanceTimersByTime(1000)
  restore(true)
  await nextTick()
  await submit()
  expect(vi.mocked(adminAPI.updatePost).mock.calls[0]![1].title).toMatchObject({ 'ru-RU': 'Новости', 'zh-CN': '消息' })
})

it('opens a banner on its populated translation and keeps it when adding a Russian title', async () => {
  vi.mocked(adminAPI.getBanners).mockResolvedValue(response([{
    id: 3, name: 'promo', image: '/banner.jpg', title: { 'zh-CN': '优惠' },
  }]))
  app = createApp(Banners)
  app.use(i18n).mount(root)
  await nextTick()
  await nextTick()
  await click('admin.banners.actions.edit')
  const input = root.querySelector<HTMLInputElement>(`input[placeholder="${i18n.global.t('admin.banners.form.titlePlaceholder')}"]`)!
  expect(input.value).toBe('优惠')
  await click('admin.common.ruRU')
  await fill(input, 'Скидка')
  await submit()
  expect(vi.mocked(adminAPI.updateBanner).mock.calls[0]![1].title).toMatchObject({ 'ru-RU': 'Скидка', 'zh-CN': '优惠' })
})
