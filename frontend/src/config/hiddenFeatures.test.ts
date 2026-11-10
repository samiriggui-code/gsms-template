import assert from 'node:assert/strict'
import test from 'node:test'

import {
  groupModelProviders,
  isHiddenParserEngine,
  groupWebSearchProviders,
  isHiddenDataSourceType,
  isHiddenIMPlatform,
  modelProviderDataLocationKey,
  othersGroupOpen,
  selectableDataSourceTypes,
  selectableIMPlatforms,
  showChinaIntegrations,
} from './hiddenFeatures'

const hidden = { showChina: false }
const shown = { showChina: true }

test('China-only integrations are hidden by default', () => {
  assert.equal(showChinaIntegrations(), false)
  assert.equal(isHiddenIMPlatform('wecom'), true)
  assert.equal(isHiddenDataSourceType('yuque'), true)
})

test('the runtime switch shows them again', () => {
  const g = globalThis as { window?: unknown }
  const previous = g.window
  try {
    g.window = { __RUNTIME_CONFIG__: { SHOW_CHINA_INTEGRATIONS: 'true' } }
    assert.equal(showChinaIntegrations(), true)
    assert.equal(isHiddenIMPlatform('wecom'), false)
    g.window = { __RUNTIME_CONFIG__: { SHOW_CHINA_INTEGRATIONS: 'n/importe' } }
    assert.equal(showChinaIntegrations(), false)
  } finally {
    g.window = previous
  }
})

test('messaging picker keeps telegram, slack, mattermost and lark', () => {
  const options = ['wecom', 'feishu', 'lark', 'slack', 'telegram', 'dingtalk', 'mattermost', 'wechat', 'qqbot', 'yunzhijia']
    .map((value) => ({ value }))
  assert.deepEqual(
    selectableIMPlatforms(options, '', hidden).map((o) => o.value),
    ['lark', 'slack', 'telegram', 'mattermost'],
  )
  assert.equal(selectableIMPlatforms(options, '', shown).length, options.length)
})

test('an existing channel keeps its hidden platform in the picker', () => {
  const options = [{ value: 'wecom' }, { value: 'slack' }, { value: 'dingtalk' }]
  assert.deepEqual(
    selectableIMPlatforms(options, 'dingtalk', hidden).map((o) => o.value),
    ['slack', 'dingtalk'],
  )
})

test('data source picker keeps confluence, gitlab, notion, rss, seafile and lark', () => {
  const defs = ['feishu', 'lark', 'feishu_drive', 'lark_drive', 'notion', 'confluence', 'yuque', 'dingtalk', 'ima', 'gitlab', 'rss', 'seafile']
    .map((type) => ({ type }))
  assert.deepEqual(
    selectableDataSourceTypes(defs, '', hidden).map((d) => d.type),
    ['lark', 'lark_drive', 'notion', 'confluence', 'gitlab', 'rss', 'seafile'],
  )
  assert.deepEqual(
    selectableDataSourceTypes(defs, 'yuque', hidden).map((d) => d.type),
    ['lark', 'lark_drive', 'notion', 'confluence', 'yuque', 'gitlab', 'rss', 'seafile'],
  )
})

test('model vendors: preferred first, China ones in the other group, none dropped', () => {
  const ids = ['generic', 'aliyun', 'zhipu', 'volcengine', 'openai', 'deepseek', 'azure_openai', 'anthropic',
    'gemini', 'openrouter', 'litellm', 'jina', 'nvidia', 'cohere', 'elevenlabs', 'moonshot']
  const { main, others } = groupModelProviders(ids.map((value) => ({ value })), shown)
  assert.deepEqual(main.map((p) => p.value), [
    'openrouter', 'anthropic', 'openai', 'generic', 'jina', 'cohere', 'gemini', 'azure_openai', 'elevenlabs',
    'litellm', 'nvidia',
  ])
  assert.deepEqual(others.map((p) => p.value), ['aliyun', 'zhipu', 'volcengine', 'deepseek', 'moonshot'])
  assert.equal(main.length + others.length, ids.length)
  assert.deepEqual(groupModelProviders(null), { main: [], others: [] })
})

test('web search vendors: China ones in the other group, order kept', () => {
  const ids = ['duckduckgo', 'baidu', 'bing', 'zhipu', 'searxng', 'metaso', 'bocha', 'deepseek', 'tavily']
  const { main, others } = groupWebSearchProviders(ids.map((id) => ({ id })), shown)
  assert.deepEqual(main.map((p) => p.id), ['duckduckgo', 'bing', 'searxng', 'tavily'])
  assert.deepEqual(others.map((p) => p.id), ['baidu', 'zhipu', 'metaso', 'bocha', 'deepseek'])
})

test('the other group opens on demand, on search, or when it holds the current value', () => {
  const others = [{ value: 'aliyun' }, { value: 'zhipu' }]
  assert.equal(othersGroupOpen(others, {}), false)
  assert.equal(othersGroupOpen(others, { expanded: true }), true)
  assert.equal(othersGroupOpen(others, { query: '  ' }), false)
  assert.equal(othersGroupOpen(others, { query: 'zhi' }), true)
  assert.equal(othersGroupOpen(others, { current: 'zhipu' }), true)
  assert.equal(othersGroupOpen(others, { current: 'openai' }), false)
  assert.equal(othersGroupOpen([{ id: 'baidu' }], { current: 'baidu' }), true)
})

test('data location line only for vendors whose default host is in China', () => {
  assert.equal(modelProviderDataLocationKey('volcengine'), 'hiddenIntegrations.dataLocation.china')
  assert.equal(modelProviderDataLocationKey('openai'), '')
  assert.equal(modelProviderDataLocationKey('moonshot'), '')
  assert.equal(modelProviderDataLocationKey(undefined), '')
})

test('China vendors are hidden, except the one of the entry being edited', () => {
  const models = [{ value: 'openai' }, { value: 'aliyun' }, { value: 'zhipu' }]
  assert.deepEqual(groupModelProviders(models, hidden).others, [])
  assert.deepEqual(groupModelProviders(models, { ...hidden, current: 'zhipu' }).others, [{ value: 'zhipu' }])
  const engines = [{ id: 'google' }, { id: 'baidu' }]
  assert.deepEqual(groupWebSearchProviders(engines, hidden).others, [])
  assert.deepEqual(groupWebSearchProviders(engines, { ...hidden, current: 'baidu' }).others, [{ id: 'baidu' }])
  assert.deepEqual(groupWebSearchProviders(engines, hidden).main, [{ id: 'google' }])
})

test('every Chinese parser engine is hidden, the European ones stay', () => {
  for (const name of ['mineru', 'mineru_cloud', 'paddleocr_vl', 'paddleocr_vl_cloud']) {
    assert.equal(isHiddenParserEngine(name), true, name)
  }
  for (const name of ['builtin', 'simple', 'anydoc', 'docling', 'mistral_ocr']) {
    assert.equal(isHiddenParserEngine(name), false, name)
  }
})
