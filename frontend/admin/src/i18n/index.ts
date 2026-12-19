import { createI18n } from 'vue-i18n'
import ruRU from './ru-RU.json'

const messages = { 'ru-RU': ruRU }

const sanitizeLinkedMessage = <T>(value: T): T => {
  if (typeof value === 'string') {
    return value.replace(/@/g, "{'@'}") as T
  }
  if (Array.isArray(value)) {
    return value.map((item) => sanitizeLinkedMessage(item)) as T
  }
  if (value && typeof value === 'object') {
    const record = value as Record<string, unknown>
    const next: Record<string, unknown> = {}
    Object.keys(record).forEach((key) => {
      next[key] = sanitizeLinkedMessage(record[key])
    })
    return next as T
  }
  return value
}

const i18n = createI18n({
  legacy: false,
  locale: 'ru-RU',
  fallbackLocale: 'ru-RU',
  messages: sanitizeLinkedMessage(messages),
})

export default i18n
