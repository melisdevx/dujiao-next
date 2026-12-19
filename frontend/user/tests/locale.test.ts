import test from 'node:test'
import assert from 'node:assert/strict'
import { detectLocale, languages, resolveLocale, shortLabel } from '../src/i18n/locale.ts'
import { getLocalizedText } from '../src/utils/resellerSiteConfig.ts'
import { buildSkuDisplayTextFromSnapshot, formatSkuSpecValues } from '../src/utils/sku.ts'

test('a manual choice wins over browser and time zone', () => {
  for (const { code, short } of languages) {
    assert.equal(resolveLocale(code, ['zh-Hant'], 'Asia/Kolkata'), code)
    assert.equal(shortLabel(code), short)
  }
})

test('language order, Chinese scripts and regional variants', () => {
  for (const [tag, expected] of Object.entries({
    'ru-KZ': 'ru-RU', be: 'ru-RU', 'be-BY': 'ru-RU', 'en-IN': 'en-US',
    'en-GB': 'en-US', 'en-US': 'en-US', hi: 'en-US', 'ta-IN': 'en-US',
    'bn-IN': 'en-US', 'zh-Hans-HK': 'zh-CN', zh: 'zh-CN', 'zh_SG': 'zh-CN',
    'zh-Hant': 'zh-TW', 'zh-HK': 'zh-TW', 'zh-TW': 'zh-TW', 'zh-MO': 'zh-TW',
  })) {
    assert.equal(resolveLocale('bad', ['fr-FR', tag, 'ru'], 'Asia/Shanghai'), expected, tag)
  }
  assert.equal(resolveLocale(null, ['es-US', 'zh', 'en'], 'Europe/Minsk'), 'zh-CN')
})

test('when no language matches, use region, then time zone, then Russian', () => {
  assert.equal(resolveLocale(null, ['es-US'], 'Asia/Shanghai'), 'en-US')
  assert.equal(resolveLocale(null, [], 'Asia/Calcutta'), 'en-US')
  assert.equal(resolveLocale(null, ['!'], 'Asia/Taipei'), 'zh-TW')
  assert.equal(resolveLocale(null, [], 'America/New_York'), 'en-US')
  assert.equal(resolveLocale(null, ['fr'], 'Asia/Shanghai'), 'zh-CN')
  assert.equal(resolveLocale(null, [], 'UTC'), 'ru-RU')
  assert.equal(resolveLocale(null, ['fr-FR'], 'Europe/Paris'), 'ru-RU')
})

test('browser detection works in webviews without Intl.Locale or time zone data', (t) => {
  const originalLocale = Object.getOwnPropertyDescriptor(Intl, 'Locale')!
  const originalStorage = Object.getOwnPropertyDescriptor(globalThis, 'localStorage')
  const originalNavigator = Object.getOwnPropertyDescriptor(globalThis, 'navigator')
  t.after(() => {
    Object.defineProperty(Intl, 'Locale', originalLocale)
    for (const [key, descriptor] of [['localStorage', originalStorage], ['navigator', originalNavigator]] as const) {
      if (descriptor) Object.defineProperty(globalThis, key, descriptor)
      else Reflect.deleteProperty(globalThis, key)
    }
  })
  t.mock.method(Intl, 'DateTimeFormat', () => { throw new Error('unavailable') })
  Object.defineProperty(globalThis, 'localStorage', { configurable: true, value: { getItem: () => 'zh-TW' } })
  assert.equal(detectLocale(), 'zh-TW')
  Object.defineProperty(globalThis, 'localStorage', { configurable: true, get() { throw new Error('disabled') } })
  const browser = { languages: ['fr-FR', 'zh-Hans-HK'], language: 'en-GB' }
  Object.defineProperty(globalThis, 'navigator', { configurable: true, value: browser })
  Reflect.deleteProperty(Intl, 'Locale')
  assert.equal(detectLocale(), 'zh-CN')
  browser.languages = ['zh_Hant_TW']
  assert.equal(detectLocale(), 'zh-TW')
  browser.languages = []
  assert.equal(detectLocale(), 'en-US')
  browser.language = 'fr-FR'
  assert.equal(detectLocale(), 'ru-RU')
})

test('catalogue, SKU and saved order content agree on exact and missing translations', () => {
  const text = { 'ru-RU': 'Красный', 'en-US': 'Red', 'zh-CN': '红', 'zh-TW': '紅' }
  for (const { code } of languages) {
    const partial = { ...text, [code]: '  ' }
    const fallback = { 'ru-RU': 'Red', 'en-US': 'Красный', 'zh-CN': '紅', 'zh-TW': '红' }[code]
    assert.equal(getLocalizedText(text, code), text[code])
    assert.equal(formatSkuSpecValues(text, code), text[code])
    assert.equal(getLocalizedText(partial, code), fallback)
    assert.equal(buildSkuDisplayTextFromSnapshot(JSON.stringify({ spec_values: partial }), { locale: code }), fallback)
  }
  assert.equal(getLocalizedText(' Legacy title ', 'ru-RU'), 'Legacy title')
  assert.equal(getLocalizedText({ 'zh-TW': '繁體' }, 'ru-RU'), '繁體')
  assert.equal(formatSkuSpecValues({ Color: text, Size: 'XL' }, 'ru-RU'), 'Color:Красный / Size:XL')
})

test('Russian storefront translations cover all English keys and preserve named parameters', async () => {
  const { readFileSync } = await import('node:fs')
  const bundle = (code: string) => JSON.parse(readFileSync(new URL(`../src/i18n/locales/${code}.json`, import.meta.url), 'utf8'))
  const compare = (original: any, translated: any, path: string) => {
    if (typeof original === 'string') {
      assert.equal(typeof translated, 'string', path)
      assert.ok(!original.trim() || translated.trim(), path)
      assert.deepEqual(translated.match(/\{\w+\}/g)?.sort(), original.match(/\{\w+\}/g)?.sort(), path)
      return
    }
    assert.deepEqual(Object.keys(translated).sort(), Object.keys(original).sort(), path)
    for (const key of Object.keys(original)) compare(original[key], translated[key], path + '.' + key)
  }
  compare(bundle('en-US'), bundle('ru-RU'), 'storefront')
})

test('price presentation keeps decimal precision in every template', async () => {
  const { displayAmount, displayCentsParts, displayFeeRate, centsToAmount } = await import('../src/utils/money.ts')
  const { splitPrice } = await import('../src/templates/atelier/utils/price.ts')
  assert.equal(centsToAmount(1230), '12.30')
  assert.equal(displayAmount('12.30', 'ru-RU', 'RUB'), '12,30 RUB')
  assert.equal(displayAmount('-0.00001000', 'ru-RU'), '-0,00001000')
  for (const code of ['en-US', 'zh-CN', 'zh-TW', 'ru-RU']) {
    const text = displayAmount('123.45', code)
    assert.equal(text, code === 'ru-RU' ? '123,45' : '123.45')
    const parts = splitPrice(text)
    assert.equal(parts.int + parts.dec, text)
    const item = displayCentsParts(12345, code)
    assert.equal(item.integer + item.decimal, text)
    assert.equal(displayFeeRate(125, code), code === 'ru-RU' ? '1,25\u00a0%' : '1.25%')
  }
})
