export const languages = [
    { code: 'ru-RU', name: 'Русский', short: 'RU' },
    { code: 'en-US', name: 'English', short: 'EN' },
    { code: 'zh-CN', name: '简体中文', short: '简' },
    { code: 'zh-TW', name: '繁體中文', short: '繁' },
] as const

type Locale = (typeof languages)[number]['code']
export const defaultLocale = 'ru-RU'

export const isSupported = (value: string | null): value is Locale =>
    languages.some(lang => lang.code === value)

export const shortLabel = (locale: string) =>
    languages.find(lang => lang.code === locale)?.short ?? 'RU'

const indianLanguages = new Set([
    'as', 'bn', 'brx', 'doi', 'gu', 'hi', 'kn', 'kok', 'ks', 'mai', 'ml',
    'mni', 'mr', 'ne', 'or', 'pa', 'sa', 'sat', 'sd', 'ta', 'te', 'ur',
])

function parseLanguageTag(tag: string) {
    if (typeof tag !== 'string') return
    const normalized = tag.trim().replace(/_/g, '-')
    if (typeof Intl !== 'undefined' && typeof Intl.Locale === 'function') {
        try {
            return new Intl.Locale(normalized)
        } catch {
            return
        }
    }
    // Older embedded browsers still expose language, script and region in navigator.
    const parts = /^([a-z]{2,3})(?:-([a-z]{4}))?(?:-([a-z]{2}|\d{3}))?$/i.exec(normalized)
    if (!parts?.[1]) return
    return {
        language: parts[1].toLowerCase(),
        script: parts[2],
        region: parts[3]?.toUpperCase(),
    }
}

// Explicit language preferences take precedence over regional hints.
export function resolveLocale(saved: string | null, preferences: readonly string[], timeZone: string): Locale {
    if (isSupported(saved)) return saved
    let regional: Locale | undefined
    for (const tag of preferences) {
        const locale = parseLanguageTag(tag)
        if (!locale) continue
        const { language, region } = locale
        if (language === 'ru' || language === 'be') return 'ru-RU'
        if (language === 'zh' || language === 'yue') {
            const script = locale.script?.toLowerCase()
            if (script === 'hans') return 'zh-CN'
            return script === 'hant' || language === 'yue' || ['TW', 'HK', 'MO'].includes(region ?? '')
                ? 'zh-TW' : 'zh-CN'
        }
        if (language === 'en' || indianLanguages.has(language)) return 'en-US'
        if (region === 'IN' || region === 'US') regional ??= 'en-US'
        if (region === 'CN') regional ??= 'zh-CN'
        if (region === 'HK' || region === 'TW' || region === 'MO') regional ??= 'zh-TW'
        if (region === 'RU' || region === 'BY') regional ??= 'ru-RU'
    }
    if (regional) return regional
    if (/^Asia\/(Shanghai|Urumqi|Chongqing)$/.test(timeZone)) return 'zh-CN'
    if (/^Asia\/(Taipei|Hong_Kong|Macau)$/.test(timeZone)) return 'zh-TW'
    if (/^Asia\/(Calcutta|Kolkata)$|^America\/(New_York|Chicago|Denver|Los_Angeles|Phoenix|Anchorage|Detroit|Indiana\/.+|Boise)$|^Pacific\/Honolulu$/.test(timeZone)) return 'en-US'
    return defaultLocale
}

export function detectLocale(): Locale {
    try {
        const saved = localStorage.getItem('locale')
        if (isSupported(saved)) return saved
    } catch {
        // Storage may be disabled in private browsing.
    }
    let timeZone = ''
    try {
        timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone
    } catch {
        // Time zone data is optional, even when the language preference is available.
    }
    const preferences = [...(navigator.languages || []), navigator.language || '']
    return resolveLocale(null, preferences, timeZone)
}
