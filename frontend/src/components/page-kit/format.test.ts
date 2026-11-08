import assert from 'node:assert/strict'
import { test } from 'node:test'
import { stateTone, stateTag, detailLines, registerStateThemes } from './states.ts'
import { csvCell, toCsv } from './csv.ts'

test('un état connu prend sa couleur, un état inconnu reste neutre', () => {
  assert.equal(stateTone('FAIT'), 'ok')
  assert.equal(stateTone('EN_RETARD'), 'alert')
  assert.equal(stateTone('EN_ATTENTE'), 'pending')
  assert.equal(stateTone('INCONNU'), 'neutral')
  assert.deepEqual(stateTag('EN_ATTENTE'), { theme: 'default', variant: 'light-outline' })
})

test('une appli ajoute ses propres états', () => {
  assert.equal(stateTone('EXPEDIE'), 'neutral')
  registerStateThemes({ EXPEDIE: 'success' })
  assert.equal(stateTone('EXPEDIE'), 'ok')
})

test('détails de refus en lignes lisibles', () => {
  assert.deepEqual(detailLines(['a', { message: 'b' }, null]), ['a', 'b'])
  assert.deepEqual(detailLines({ champ_requis: 'nom' }), ['champ requis : nom'])
  assert.deepEqual(detailLines(undefined), [])
})

test('export CSV : séparateur français, formules neutralisées', () => {
  assert.equal(csvCell('=SOMME(A1)'), "'=SOMME(A1)")
  assert.equal(csvCell('a;b'), '"a;b"')
  assert.ok(toCsv(['x'], [['1']]).startsWith('﻿x\r\n1'))
})
