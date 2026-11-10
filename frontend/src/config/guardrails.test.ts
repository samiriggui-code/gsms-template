import assert from 'node:assert/strict'
import test from 'node:test'
import { defaultGuardrailsConfig, parseBlockedTerms } from './guardrails'

test('parseBlockedTerms keeps one trimmed term per line, without blanks or repeats', () => {
  assert.deepEqual(parseBlockedTerms('  Salaire \n\nsalaire\nconcurrent    X\n'), ['Salaire', 'concurrent X'])
  assert.deepEqual(parseBlockedTerms(''), [])
})

test('defaultGuardrailsConfig matches the server default: log only, every check on', () => {
  assert.deepEqual(defaultGuardrailsConfig(), {
    mode: 'log',
    detect_injection: true,
    mask_personal_data: true,
    detect_prompt_leak: true,
    blocked_terms: [],
    blocked_message: '',
  })
})
