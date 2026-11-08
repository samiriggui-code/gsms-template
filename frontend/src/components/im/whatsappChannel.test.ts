import assert from 'node:assert/strict'
import test from 'node:test'
import frFR from '../../i18n/locales/fr-FR.ts'
import enUS from '../../i18n/locales/en-US.ts'
import {
  WHATSAPP_SETUP_STEPS,
  generateVerifyToken,
  missingWhatsAppFields,
} from './whatsappChannel.ts'

test('missingWhatsAppFields lists every empty required credential', () => {
  assert.deepEqual(missingWhatsAppFields({}), ['phone_number_id', 'access_token', 'app_secret', 'verify_token'])
  assert.deepEqual(missingWhatsAppFields(undefined), ['phone_number_id', 'access_token', 'app_secret', 'verify_token'])
  assert.deepEqual(missingWhatsAppFields({
    phone_number_id: '106540352242922', access_token: 'EAAG', app_secret: '  ', verify_token: 'abc',
  }), ['app_secret'])
  assert.deepEqual(missingWhatsAppFields({
    phone_number_id: '1', access_token: 't', app_secret: 's', verify_token: 'v',
  }), [])
})

test('generateVerifyToken returns 32 hex characters', () => {
  assert.equal(generateVerifyToken((b) => { b.fill(0xab) }), 'ab'.repeat(16))
  const token = generateVerifyToken()
  assert.match(token, /^[0-9a-f]{32}$/)
  assert.notEqual(token, generateVerifyToken())
})

test('the setup guide, labels and privacy note exist in French and English', () => {
  for (const [name, locale] of [['fr-FR', frFR], ['en-US', enUS]] as const) {
    const im = (locale as any).agentEditor.im
    assert.equal(typeof im.whatsapp, 'string', `${name}: platform label`)
    for (const key of ['whatsappConsole', 'whatsappModeHint', 'whatsappPrivacy', 'whatsappWindow',
      'whatsappTextOnly', 'whatsappGuideTitle', 'whatsappWebhookAfterSave', 'whatsappGenerateToken',
      'whatsappMissingFields']) {
      assert.ok(String(im[key] || '').length > 0, `${name}: ${key}`)
    }
    for (const step of WHATSAPP_SETUP_STEPS) {
      assert.ok(String(im.whatsappSteps?.[step] || '').length > 0, `${name}: whatsappSteps.${step}`)
    }
  }
})

test('the French copy never claims compliance nor presents a recommendation as an obligation', () => {
  const im = (frFR as any).agentEditor.im
  const all = [im.whatsappPrivacy, im.whatsappWindow, ...Object.values(im.whatsappSteps)].join(' ').toLowerCase()
  assert.ok(!all.includes('conforme'), 'no compliance verdict')
  assert.ok(!all.includes('obligatoire'), 'no invented obligation')
})
