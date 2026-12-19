export type ResellerLocale = 'ru-RU' | 'zh-CN' | 'zh-TW' | 'en-US'
export type ResellerLocalizedText = Record<ResellerLocale, string>

export const resellerLocales: ResellerLocale[] = ['ru-RU', 'zh-CN', 'zh-TW', 'en-US']

export const blankLocalizedText = (): ResellerLocalizedText => ({
  'ru-RU': '',
  'zh-CN': '',
  'zh-TW': '',
  'en-US': '',
})

export const getLocalizedText = (
  value: Partial<ResellerLocalizedText> | Record<string, unknown> | string | undefined | null,
  locale: string,
) => {
  if (!value) return ''
  if (typeof value === 'string') return value.trim()

  const fallbacks = locale.startsWith('zh')
    ? ['zh-CN', 'zh-TW', 'en-US', 'ru-RU']
    : ['ru-RU', 'en-US', 'zh-CN', 'zh-TW']
  const candidates = [
    ...[locale, ...fallbacks].map(key => value[key as keyof typeof value]),
    ...Object.values(value),
  ]
  for (const item of candidates) {
    if (typeof item === 'string' && item.trim()) return item.trim()
  }
  return ''
}

export const normalizeLocalizedTextForForm = (
  value?: Partial<ResellerLocalizedText> | Record<string, unknown> | null,
): ResellerLocalizedText => ({
  'ru-RU': String(value?.['ru-RU'] || ''),
  'zh-CN': String(value?.['zh-CN'] || ''),
  'zh-TW': String(value?.['zh-TW'] || ''),
  'en-US': String(value?.['en-US'] || ''),
})

export const normalizeFooterLinksForForm = (
  links?: Array<{ name?: Partial<ResellerLocalizedText> | Record<string, unknown>; url?: string }> | null,
) =>
  Array.isArray(links)
    ? links.map((item) => ({
        name: normalizeLocalizedTextForForm(item.name),
        url: String(item.url || ''),
      }))
    : []

export const canEditResellerSiteConfig = (profile?: { status?: string } | null) =>
  profile?.status === 'active'
