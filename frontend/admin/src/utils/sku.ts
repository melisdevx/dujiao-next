const SUPPORTED_LOCALES = ['ru-RU', 'zh-CN', 'zh-TW', 'en-US'] as const

const normalizeText = (value: unknown) => String(value ?? '').trim()

const normalizeLocaleCode = (locale?: unknown) => normalizeText(locale).toLowerCase()

const localeFallbacks = (locale?: string) => {
  const normalized = normalizeLocaleCode(locale)
  switch (normalized) {
    case 'zh-tw':
    case 'zh-hk':
    case 'zh-mo':
      return ['zh-TW', 'zh-CN', 'en-US', 'ru-RU']
    case 'en':
    case 'en-us':
      return ['en-US', 'ru-RU', 'zh-CN', 'zh-TW']
    case 'zh':
    case 'zh-cn':
      return ['zh-CN', 'zh-TW', 'en-US', 'ru-RU']
    default:
      return ['ru-RU', 'en-US', 'zh-CN', 'zh-TW']
  }
}

const isLocalizedObject = (value: unknown): value is Record<string, unknown> => {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return false
  const keys = Object.keys(value)
  if (keys.length === 0) return false
  return keys.every((key) => SUPPORTED_LOCALES.includes(key as typeof SUPPORTED_LOCALES[number]))
}

const resolveLocalizedText = (row: Record<string, unknown>, locale?: string) => {
  const chain = localeFallbacks(locale)
  for (const code of chain) {
    const text = normalizeText(row[code])
    if (text) return text
  }
  for (const code of SUPPORTED_LOCALES) {
    const text = normalizeText(row[code])
    if (text) return text
  }
  return ''
}

const formatSpecValue = (value: unknown, locale?: string): string => {
  if (Array.isArray(value)) {
    return value.map((entry) => formatSpecValue(entry, locale)).filter(Boolean).join(', ')
  }
  if (value === null || value === undefined) return ''
  if (isLocalizedObject(value)) {
    return resolveLocalizedText(value, locale)
  }
  if (typeof value === 'object') {
    try {
      return JSON.stringify(value)
    } catch {
      return ''
    }
  }
  return normalizeText(value)
}

export const formatSkuSpecValues = (specValues: unknown, locale?: string) => {
  if (!specValues || typeof specValues !== 'object' || Array.isArray(specValues)) return ''
  const row = specValues as Record<string, unknown>
  const name = resolveLocalizedText(row, locale)
  const attributes = Object.entries(row)
    .filter(([key]) => !SUPPORTED_LOCALES.includes(key as typeof SUPPORTED_LOCALES[number]))
    .map(([key, value]) => {
      const keyText = normalizeText(key)
      const valueText = formatSpecValue(value, locale)
      if (!valueText) return ''
      if (!keyText) return valueText
      return `${keyText}: ${valueText}`
    })
  return [name, ...attributes].filter(Boolean).join(' / ')
}

export const formatCurrentLocaleSkuSpec = (specValues: Record<string, string> | undefined, locale: string) => {
  if (specValues && SUPPORTED_LOCALES.some((code) => code in specValues)) {
    return normalizeText(specValues[locale])
  }
  return formatSkuSpecValues(specValues, locale)
}

export const resolveSkuCodeFromSnapshot = (snapshot: unknown, options?: { defaultLabel?: string }) => {
  if (!snapshot || typeof snapshot !== 'object' || Array.isArray(snapshot)) return ''
  const row = snapshot as Record<string, unknown>
  const rawCode = normalizeText(row.sku_code)
  if (!rawCode) return ''
  if (rawCode.toUpperCase() === 'DEFAULT') {
    return normalizeText(options?.defaultLabel)
  }
  return rawCode
}

export const resolveSkuSpecFromSnapshot = (snapshot: unknown, locale?: string) => {
  if (!snapshot || typeof snapshot !== 'object' || Array.isArray(snapshot)) return ''
  const row = snapshot as Record<string, unknown>
  return formatSkuSpecValues(row.spec_values, locale)
}

// formatSkuDisplayLabel 构造"规格 · 编码"展示文本，spec 和 code 有任一显示，都有则拼接。
// 用于订单列表、退款列表等后台管理界面统一 SKU 展示。
export const formatSkuDisplayLabel = (snapshot: unknown, locale?: string) => {
  const spec = resolveSkuSpecFromSnapshot(snapshot, locale)
  const code = resolveSkuCodeFromSnapshot(snapshot)
  if (spec && code) return `${spec} · ${code}`
  return spec || code
}
