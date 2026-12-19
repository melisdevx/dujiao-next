import { expect, test } from 'vitest'
import i18n from './index'

test('the admin interface only loads Russian, independently of storefront preferences', () => {
  expect(i18n.global.availableLocales).toEqual(['ru-RU'])
  expect(i18n.global.locale.value).toBe('ru-RU')
  expect(i18n.global.t('admin.login.submit')).toBe('Войти')
  expect(i18n.global.t('admin.common.save')).toBe('Сохранить')
  expect(i18n.global.t('admin.common.selectedFiles', { count: 3 })).toContain('3')
})

test('renders literal template and regex syntax in Russian help text', () => {
  expect(i18n.global.t('admin.products.form.manualFormFieldRegexPlaceholder')).toContain('{10}')
  expect(i18n.global.t('admin.settings.notification.templates.variableHint')).toContain('{{order_no}}')
})
