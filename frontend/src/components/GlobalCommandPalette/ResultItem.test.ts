import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { parse } from '@vue/compiler-sfc'
import { createSSRApp } from 'vue'
import { renderToString } from '@vue/server-renderer'

const { descriptor } = parse(readFileSync(new URL('./ResultItem.vue', import.meta.url), 'utf8'))

test('result titles and descriptions render untrusted names as text', async () => {
  const app = createSSRApp({
    template: descriptor.template!.content,
    data: () => ({
      index: 0, selected: false, iconName: '', badge: '', badgeVariant: '', score: null, shortcut: null,
      title: '<img src=x onerror=alert(1)>', subtitle: '<svg onload=alert(1)>workspace</svg>',
    }),
    methods: { onHover() {} },
  })
  // Composants shadcn et icônes remplacés par des stubs qui rendent leur slot : le test porte sur
  // l'échappement du texte fourni par le serveur, pas sur le rendu des composants d'UI.
  const passthrough = { props: ['as'], template: '<div><slot /></div>' }
  for (const name of ['Item', 'Badge', 'Kbd']) app.component(name, passthrough)
  for (const name of ['AppIcon', 'ResourceIcon', 'TIcon']) app.component(name, { template: '<span />' })
  const html = await renderToString(app)
  assert.ok(!html.includes('<img'))
  assert.ok(!html.includes('<svg'))
  assert.ok(html.includes('&lt;img'))
  assert.ok(html.includes('&lt;svg'))
})

test('result row never injects raw HTML', () => {
  assert.doesNotMatch(descriptor.template!.content, /v-html/)
})
