import assert from 'node:assert/strict'
import test from 'node:test'

import {
  isHiddenParserEngine,
  isHiddenDataSourceType,
  isHiddenIMPlatform,
  selectableDataSourceTypes,
  selectableIMPlatforms,
  showChinaIntegrations,
  sortModelProviders,
} from './hiddenFeatures'

const hidden = { showChina: false }
const shown = { showChina: true }

test('China-only integrations are hidden by default', () => {
  assert.equal(showChinaIntegrations(), false)
})

test('the runtime switch shows them again', () => {
  const g = globalThis as { window?: unknown }
  const previous = g.window
  try {
    g.window = { __RUNTIME_CONFIG__: { SHOW_CHINA_INTEGRATIONS: 'true' } }
    assert.equal(showChinaIntegrations(), true)
    g.window = { __RUNTIME_CONFIG__: { SHOW_CHINA_INTEGRATIONS: 'n/importe' } }
    assert.equal(showChinaIntegrations(), false)
  } finally {
    g.window = previous
  }
})

test('messaging picker keeps telegram, slack, mattermost and whatsapp', () => {
  const options = ['slack', 'telegram', 'mattermost', 'whatsapp'].map((value) => ({ value }))
  assert.deepEqual(
    selectableIMPlatforms(options, '', hidden).map((o) => o.value),
    ['slack', 'telegram', 'mattermost', 'whatsapp'],
  )
  assert.equal(selectableIMPlatforms(options, '', shown).length, options.length)
  assert.equal(isHiddenIMPlatform('slack'), false)
})

test('data source picker keeps confluence, gitlab, notion, rss and seafile', () => {
  const defs = ['notion', 'confluence', 'gitlab', 'rss', 'seafile'].map((type) => ({ type }))
  assert.deepEqual(
    selectableDataSourceTypes(defs, '', hidden).map((d) => d.type),
    ['notion', 'confluence', 'gitlab', 'rss', 'seafile'],
  )
  assert.equal(isHiddenDataSourceType('notion'), false)
})

test('model vendors: preferred first, the others in the order received, none dropped', () => {
  const ids = ['generic', 'openai', 'azure_openai', 'anthropic', 'gemini', 'openrouter', 'litellm', 'jina', 'nvidia',
    'cohere', 'elevenlabs']
  const sorted = sortModelProviders(ids.map((value) => ({ value })))
  assert.deepEqual(sorted.map((p) => p.value), [
    'openrouter', 'anthropic', 'openai', 'generic', 'jina', 'cohere', 'gemini', 'azure_openai', 'elevenlabs',
    'litellm', 'nvidia',
  ])
  assert.deepEqual(sortModelProviders(null), [])
})

test('self-hosted MinerU and PaddleOCR-VL are hidden, the European engines stay', () => {
  for (const name of ['mineru', 'paddleocr_vl']) {
    assert.equal(isHiddenParserEngine(name), true, name)
  }
  for (const name of ['builtin', 'simple', 'anydoc', 'docling', 'mistral_ocr']) {
    assert.equal(isHiddenParserEngine(name), false, name)
  }
})
