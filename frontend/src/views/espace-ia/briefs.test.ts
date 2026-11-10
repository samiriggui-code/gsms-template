import assert from 'node:assert/strict'
import test from 'node:test'
import {
  BRIEF_READY_KIND,
  briefReaderNext,
  briefTarget,
  briefText,
  notificationActions,
  playbackRefused,
  type BriefReaderState,
} from './briefs.ts'
import { AUTOMATION_TEMPLATES, templateDraft } from './automationTemplates.ts'
import fr from './i18n/fr-FR.ts'
import en from './i18n/en-US.ts'

test('une notification de brief prêt mène à la conversation de l\'exécution et propose la lecture', () => {
  const n = { kind: BRIEF_READY_KIND, link: '/platform/chat/abc-123?run=r-9', title: 'Brief du matin' }
  assert.deepEqual(briefTarget(n), { sessionId: 'abc-123', runId: 'r-9', path: '/platform/chat/abc-123' })
  assert.deepEqual(notificationActions(n), {
    open: '/platform/chat/abc-123',
    listen: { sessionId: 'abc-123', runId: 'r-9', path: '/platform/chat/abc-123' },
  })
  assert.deepEqual(briefTarget({ kind: BRIEF_READY_KIND, link: '/platform/chat/abc' }),
    { sessionId: 'abc', runId: '', path: '/platform/chat/abc' })
})

test('les autres notifications s\'ouvrent comme avant, sans bouton de lecture', () => {
  for (const kind of ['automation.succeeded', 'automation.failed', 'automation.paused', 'automation.awaiting_approval']) {
    const n = { kind, link: '/platform/automations/a1?run=r1' }
    assert.equal(briefTarget(n), null, kind)
    assert.deepEqual(notificationActions(n), { open: '/platform/automations/a1?run=r1', listen: null })
  }
})

test('un lien de brief inattendu ne propose rien à lire', () => {
  for (const link of ['', '/platform/automations/a1', 'https://exemple.fr/platform/chat/x', '/platform/chat/',
    '/platform/chat/a/b', '/platform/chat/%E0%A4%A']) {
    assert.equal(briefTarget({ kind: BRIEF_READY_KIND, link }), null, link)
  }
  assert.equal(briefTarget(null), null)
})

test('le texte lu est la dernière réponse non vide de l\'assistant', () => {
  assert.equal(briefText([
    { role: 'user', content: 'Prépare le brief' },
    { role: 'assistant', content: 'Brief : deux sessions aujourd\'hui.' },
    { role: 'assistant', content: '   ' },
  ]), 'Brief : deux sessions aujourd\'hui.')
  assert.equal(briefText([{ role: 'user', content: 'x' }]), '')
  assert.equal(briefText(undefined), '')
})

test('lecteur : un refus du navigateur propose « Écouter le brief », jamais une lecture sans clic', () => {
  let s: BriefReaderState = 'idle'
  const step = (type: Parameters<typeof briefReaderNext>[1]['type']) => {
    const next = briefReaderNext(s, { type } as Parameters<typeof briefReaderNext>[1])
    if (next) s = next
    return next
  }
  step('START')
  assert.equal(s, 'loading')
  step('REFUSED')
  assert.equal(s, 'blocked')
  assert.equal(step('PAUSE'), null, 'rien à mettre en pause')
  step('RESUME') // le clic sur « Écouter le brief »
  assert.equal(s, 'loading')
  step('PLAYING')
  assert.equal(s, 'playing')
  step('PAUSE')
  assert.equal(s, 'paused')
  step('RESUME')
  step('PLAYING')
  assert.equal(s, 'playing')
  step('ENDED')
  assert.equal(s, 'idle')
  assert.equal(step('RESUME'), null, 'fini : rien ne reprend tout seul')
  assert.equal(step('PLAYING'), null)
  step('START')
  step('FAILED')
  assert.equal(s, 'error')
  step('STOP')
  assert.equal(s, 'idle')
  assert.equal(step('STOP'), null)
})

test('refus de lecture automatique reconnu', () => {
  assert.ok(playbackRefused({ name: 'NotAllowedError' }))
  assert.ok(!playbackRefused(new Error('réseau')))
  assert.ok(!playbackRefused(null))
})

test('modèles : le brief du matin est un jour ouvré, annoncé, court et lisible à voix haute', () => {
  const brief = AUTOMATION_TEMPLATES.find((tpl) => tpl.id === 'briefMatin')!
  assert.ok(brief)
  assert.equal(brief.cron, '0 7 * * 1-5')
  for (const tpl of AUTOMATION_TEMPLATES) {
    assert.equal(templateDraft(tpl, 'fr').announce_by_voice, tpl.announceByVoice)
  }
  assert.equal(templateDraft(brief, 'fr').announce_by_voice, true)
  assert.match(brief.instruction.fr, /250 mots au plus/)
  assert.match(brief.instruction.en, /250 words at most/)
  assert.equal(brief.name.fr, 'Brief du matin')
})

test('textes des briefs : mêmes clés en français et en anglais', () => {
  assert.deepEqual(Object.keys(fr.briefs).sort(), Object.keys(en.briefs).sort())
  assert.match(fr.briefs.announceHint, /Rien n'est lu sans votre clic/)
  assert.match(fr.briefs.readBy, /\{name\}/)
})
