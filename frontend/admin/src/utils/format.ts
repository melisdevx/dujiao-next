export const toRFC3339 = (raw?: string) => {
  if (!raw) return undefined
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return undefined
  return date.toISOString()
}

export const formatDate = (raw?: string) => {
  if (!raw) return ''
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString('ru-RU')
}

export const formatDecimal = (value?: string | number) => {
  if (value === null || value === undefined || value === '') return '-'
  return String(value).replace(/^(-?\d+)\.(\d+)$/, '$1,$2')
}

export const formatMoney = (amount?: string | number, currency?: string) => {
  const text = formatDecimal(amount)
  if (text === '-') return text
  return currency ? `${text} ${currency}` : text
}

export const hasPositiveAmount = (amount?: string | number) => {
  if (amount === null || amount === undefined || amount === '') return false
  const value = Number(amount)
  return !Number.isNaN(value) && value > 0
}

export const getLocalizedText = (jsonData: any) => {
  if (!jsonData) return ''
  if (typeof jsonData === 'string') return jsonData

  const source = jsonData as Record<string, unknown>
  const localeCandidates = ['ru-RU', 'ru', 'en-US', 'en', 'zh-CN', 'zh', 'zh-TW']
  for (const key of localeCandidates) {
    const val = source[key]
    if (val !== undefined && val !== null && String(val).trim() !== '') {
      return String(val)
    }
  }

  return String(Object.values(source).find(value => typeof value === 'string' && value.trim()) ?? '')
}
