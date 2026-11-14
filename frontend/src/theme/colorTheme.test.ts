import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { buildThemeCss, completeColors, resolveWorkspaceTheme, themeProblem } from './applyColorTheme.ts'
import { COLOR_THEME_PRESETS, DEFAULT_COLOR_THEME_ID } from './presets.ts'
import { parseTweakcnTheme, tweakcnRegistryUrl } from './parseTweakcn.ts'

const TWEAKCN_CSS = `:root {
  --background: oklch(0.9818 0.0054 95.0986);
  --foreground: oklch(0.3438 0.0269 95.7226);
  --primary: oklch(0.6171 0.1375 39.0427);
  --radius: 0.5rem;
  --font-sans: ui-sans-serif, system-ui, sans-serif;
  --shadow-sm: 0 1px 3px 0px hsl(0 0% 0% / 0.10);
}
.dark {
  --background: oklch(0.2679 0.0036 106.6427);
  --foreground: oklch(0.8074 0.0142 93.0137);
  --primary: oklch(0.6724 0.1308 38.7559);
}
@theme inline { --color-primary: var(--primary); }`

test('les thèmes intégrés sont ceux que le serveur accepte, dans le même ordre', () => {
  const go = readFileSync(new URL('../../../internal/types/ui_theme.go', import.meta.url), 'utf8')
  const block = go.match(/var UIThemePresetIDs = \[\]string\{([^}]*)\}/)
  assert.ok(block, 'UIThemePresetIDs introuvable')
  const ids = [...block[1].matchAll(/"([^"]+)"/g)].map((m) => m[1])
  assert.deepEqual(COLOR_THEME_PRESETS.map((p) => p.id), ids)
  assert.ok(ids.includes(DEFAULT_COLOR_THEME_ID))
})

test('le serveur a la copie exacte des thèmes intégrés (site public)', () => {
  const file = new URL('../../../internal/types/ui_theme_presets.json', import.meta.url)
  const copy = JSON.parse(readFileSync(file, 'utf8'))
  const expected = COLOR_THEME_PRESETS.map(({ id, name, theme, light, dark }) => ({ id, name, theme, light, dark }))
  assert.deepEqual(copy, expected, 'relancer : node scripts/export-theme-presets.mjs (depuis frontend/)')
})

test('chaque thème intégré est complet en clair et en sombre', () => {
  for (const p of COLOR_THEME_PRESETS) {
    assert.equal(themeProblem(p), null, p.id)
    for (const k of ['background', 'foreground', 'primary', 'card', 'border', 'sidebar', 'muted-foreground']) {
      assert.ok(p.light[k], `${p.id} light ${k}`)
      assert.ok(p.dark[k], `${p.id} dark ${k}`)
    }
  }
})

test('le CSS du thème couvre shadcn et les anciens jetons, sans boucle ni injection', () => {
  const css = buildThemeCss({
    theme: { radius: '0.75rem', 'font-sans': 'Inter, sans-serif', 'shadow-md': '0 2px 4px red' },
    light: { background: '#fff', foreground: '#111', primary: 'red; } body { display:none', border: '#eee' },
    dark: { background: '#111', foreground: '#eee', primary: '#f60' },
  })
  assert.match(css, /^:root:root:root:root:root:root \{/)
  assert.match(css, /:root:root:root:root:root:root\[theme-mode="dark"\] \{/)
  assert.ok(!css.includes('display:none'), 'valeur dangereuse écrite')
  assert.match(css, /--theme-font-sans: Inter, sans-serif;/)
  assert.ok(!/\n {2}--font-sans:/.test(css), 'la police doit passer par --theme-font-sans')
  for (const token of ['--td-brand-color:', '--td-bg-color-container:', '--app-radius-md:', '--td-gray-color-14:', '--td-shadow-2:', '--td-text-color-primary:', '--td-font-white-1:']) {
    assert.ok(css.includes(token), token)
  }
  // Aucune variable shadcn ne doit renvoyer vers un ancien jeton (boucle avec shadcn.css).
  assert.ok(!/\n {2}--(background|card|sidebar|primary|border|input): var\(--td-/.test(css))
})

test('completeColors déduit les couleurs manquantes', () => {
  const c = completeColors({ background: '#fff', foreground: '#000', primary: '#f00', border: '#ddd' })
  assert.equal(c.card, '#fff')
  assert.equal(c.input, '#ddd')
  assert.equal(c.ring, '#f00')
  assert.equal(c.sidebar, '#fff')
  assert.match(c['muted-foreground'], /color-mix/)
  assert.match(c.accent, /color-mix/)
  assert.match(c.muted, /color-mix/)
})

test('lit un thème tweakcn collé en CSS ou en JSON', () => {
  const css = parseTweakcnTheme(TWEAKCN_CSS)
  assert.ok(css)
  assert.equal(css.light.primary, 'oklch(0.6171 0.1375 39.0427)')
  assert.equal(css.dark.background, 'oklch(0.2679 0.0036 106.6427)')
  assert.equal(css.theme.radius, '0.5rem')
  assert.ok(css.theme['shadow-sm'])
  assert.equal(css.light.radius, undefined)
  assert.equal(css.light['color-primary'], undefined)

  const json = parseTweakcnTheme(JSON.stringify({
    name: 'claude', title: 'Claude',
    cssVars: { theme: { 'font-sans': 'Inter' }, light: { background: '#fff', primary: '#c96442', radius: '0.5rem' }, dark: { background: '#262624' } },
  }))
  assert.ok(json)
  assert.equal(json.name, 'Claude')
  assert.equal(json.theme['font-sans'], 'Inter')
  assert.equal(json.theme.radius, '0.5rem')
  assert.equal(json.dark.background, '#262624')

  assert.equal(parseTweakcnTheme('bonjour'), null)
  assert.equal(parseTweakcnTheme(':root { --radius: 1rem; }'), null)
})

test('reconnaît un lien de thème tweakcn', () => {
  assert.equal(tweakcnRegistryUrl('https://tweakcn.com/themes/cmlm09qdq000004l7a6e9681h?p=custom'), 'https://tweakcn.com/r/themes/cmlm09qdq000004l7a6e9681h.json')
  assert.equal(tweakcnRegistryUrl('https://tweakcn.com/r/themes/claude.json'), 'https://tweakcn.com/r/themes/claude.json')
  assert.equal(tweakcnRegistryUrl('https://evil.com/themes/x'), null)
})

test('le thème de l’espace : intégré, importé ou par défaut', () => {
  assert.equal(resolveWorkspaceTheme(null).id, DEFAULT_COLOR_THEME_ID)
  assert.equal(resolveWorkspaceTheme({ preset_id: 'nature' }).id, 'nature')
  assert.equal(resolveWorkspaceTheme({ preset_id: 'inconnu' }).id, DEFAULT_COLOR_THEME_ID)
  const custom = resolveWorkspaceTheme({ preset_id: 'custom', custom: { name: 'Maison', theme: {}, light: { background: '#fff', foreground: '#000', primary: '#0a0' }, dark: {} } })
  assert.equal(custom.id, 'custom')
  assert.equal(custom.name, 'Maison')
  assert.equal(resolveWorkspaceTheme({ preset_id: 'custom', custom: { name: 'x', theme: {}, light: {}, dark: {} } }).id, DEFAULT_COLOR_THEME_ID)
})
