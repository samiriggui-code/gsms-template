import assert from 'node:assert/strict'
import test from 'node:test'
import { createI18n } from 'vue-i18n'
import enUS from '../i18n/locales/en-US'
import frFR from '../i18n/locales/fr-FR'
import {
  colonSeparator,
  labelDetail,
  labelValue,
  quoteText,
  resolveUiLanguage,
  uiLanguageFromTranslation,
} from './labelDetail'

const NBSP = ' '

test('French uses a space before the colon and « » quotes', () => {
  assert.equal(labelDetail('Rechercher', 'Wiki', 'fr'), `Rechercher${NBSP}: «${NBSP}Wiki${NBSP}»`)
  assert.equal(labelValue('Action', 'Créer', 'fr-FR'), `Action${NBSP}: Créer`)
  assert.equal(colonSeparator('fr'), `${NBSP}: `)
  assert.equal(quoteText('x', 'fr'), `«${NBSP}x${NBSP}»`)
})

test('English uses a plain colon and curly quotes', () => {
  assert.equal(labelDetail('Search', 'Wiki', 'en'), 'Search: “Wiki”')
  assert.equal(labelValue('Action', 'Create', 'en-US'), 'Action: Create')
  assert.equal(colonSeparator('en'), ': ')
})

test('an empty detail leaves the label alone, and no Chinese punctuation remains', () => {
  assert.equal(labelDetail('Rechercher', '', 'fr'), 'Rechercher')
  assert.equal(labelValue('Search', '', 'en'), 'Search')
  for (const text of [labelDetail('a', 'b', 'fr'), labelDetail('a', 'b', 'en'), labelValue('a', 'b')]) {
    assert.doesNotMatch(text, /[：「」]/)
  }
})

test('the language falls back to French and follows the translator', () => {
  assert.equal(resolveUiLanguage(), 'fr')
  assert.equal(resolveUiLanguage('en-US'), 'en')
  assert.equal(resolveUiLanguage('de-DE'), 'fr')
  const { global } = createI18n({ legacy: false, locale: 'fr-FR', messages: { 'fr-FR': frFR, 'en-US': enUS } })
  assert.equal(uiLanguageFromTranslation(global.t), 'fr')
  global.locale.value = 'en-US'
  assert.equal(uiLanguageFromTranslation(global.t), 'en')
  // A stub translator that echoes keys carries no locale: French fallback.
  assert.equal(uiLanguageFromTranslation((key: string) => key), 'fr')
})

test('the shared template keys match the helper', () => {
  const { global } = createI18n({ legacy: false, locale: 'fr-FR', messages: { 'fr-FR': frFR, 'en-US': enUS } })
  assert.equal(global.t('common.colonSeparator'), colonSeparator('fr'))
  assert.equal(global.t('common.quoted', { text: 'Acme' }), quoteText('Acme', 'fr'))
  global.locale.value = 'en-US'
  assert.equal(global.t('common.colonSeparator'), colonSeparator('en'))
  assert.equal(global.t('common.quoted', { text: 'Acme' }), quoteText('Acme', 'en'))
})
