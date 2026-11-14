import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse, compileTemplate } from '@vue/compiler-sfc'
import { after, before, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createServer, type ViteDevServer } from 'vite'
import vue from '@vitejs/plugin-vue'
import { createSSRApp, h, type Component } from 'vue'
import { renderToString } from 'vue/server-renderer'
import { createI18n } from 'vue-i18n'
import fr from '../../../i18n/locales/fr-FR'
let server: ViteDevServer
let Card: Component
before(async () => {
  server = await createServer({ configFile: false, optimizeDeps: { noDiscovery: true, entries: [] }, plugins: [vue()],
    resolve: { alias: { '@': fileURLToPath(new URL('../../../', import.meta.url)) } },
    server: { middlewareMode: true, hmr: false }, appType: 'custom' })
  Card = (await server.ssrLoadModule('/src/views/chat/components/CollaborationTasks.vue')).default
  // Compile the integration component as well: both timeline branches render progress.
  const source = readFileSync(new URL('./AgentStreamDisplay.vue', import.meta.url), 'utf8')
  const { descriptor } = parse(source)
  const compiled = compileTemplate({ source: descriptor.template!.content, filename: 'AgentStreamDisplay.vue', id: 'test' })
  assert.deepEqual(compiled.errors, [])
})
after(async () => { await server?.close() })
async function render(props: Record<string, unknown>) {
  const app = createSSRApp({ render: () => h(Card, { toolLabel: () => 'Recherche web', ...props }) })
  app.use(createI18n({ legacy: false, locale: 'fr-FR', messages: { 'fr-FR': fr } }))
  return renderToString(app)
}
test('child rows expose a readable task name and current tool without a top summary', async () => {
  const html = await render({ task: { id: 'private-id', name: 'review', displayName: 'Tâche de relecture',
    sessionId: 's', runId: 'r', status: 'running', progress: { tool_name: 'web_search' } } })
  assert.match(html, /Tâche de relecture/)
  assert.match(html, /Utilisation d(?:'|&#39;)un outil · Recherche web/)
  assert.doesNotMatch(html, /collaboration-summary|private-id|<details/)
})
test('completed child rows hide obsolete running tool progress', async () => {
  const html = await render({ task: { id: 'a', displayName: 'Recherche', sessionId: 's', status: 'succeeded', progress: { tool_name: 'web_search' } } })
  assert.match(html, /Terminé/)
  assert.doesNotMatch(html, /Utilisation d(?:'|&#39;)un outil/)
})

test('only a running child animates its icon, and a sealed parent pauses it', async () => {
  for (const status of ['running', 'queued', 'waiting', 'succeeded', 'failed', 'cancelled', 'interrupted']) {
    const html = await render({ task: { id: 'a', displayName: 'Recherche', sessionId: 's', status } })
    const icon = html.match(/<svg[^>]*data-icon="agent"[^>]*>/)?.[0]
    assert.ok(icon)
    assert.equal(icon.includes('is-active'), status === 'running')
    const disclosure = html.match(/<svg[^>]*data-icon="chevron-right"[^>]*>/)?.[0]
    assert.ok(disclosure)
    assert.doesNotMatch(disclosure, /is-active/)
  }
  const sealed = await render({
    task: { id: 'a', displayName: 'Recherche', sessionId: 's', status: 'running' }, motionPaused: true,
  })
  assert.doesNotMatch(sealed, /is-active/)
})
