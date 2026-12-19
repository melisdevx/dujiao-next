import type { LocalizedText } from '@/api/types'

// Open the translation shown in the list without putting fallback text into another locale.
export const findContentLocale = (text?: LocalizedText | null) =>
  (['ru-RU', 'en-US', 'zh-CN', 'zh-TW'] as const).find((code) =>
    typeof text?.[code] === 'string' && text[code].trim() !== '',
  )
