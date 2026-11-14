/**
 * Applique un thème de couleurs (format tweakcn / shadcn) à toute l'interface.
 *
 * Le thème est injecté dans un élément <style id="gs-color-theme"> placé à la fin de <head>,
 * avec des sélecteurs plus forts que toutes les feuilles du projet (`:root` répété six fois ;
 * theme-tweakcn.css en a quatre). Il contient :
 * 1. les variables shadcn du thème (background, primary, sidebar…), qui pilotent les
 *    composants de components/ui ;
 * 2. un « pont » qui en dérive les anciens jetons (--td-*, --app-radius-*, ombres, police) lus
 *    par les styles Less des écrans, pour que tout suive le thème choisi, y compris ce qui
 *    n'est pas encore reconstruit en shadcn.
 *
 * Le mode clair / sombre reste un choix personnel (attribut theme-mode sur <html>).
 */
import { COLOR_THEME_PRESETS, DEFAULT_COLOR_THEME_ID, findColorThemePreset } from './presets'
import type { ColorThemePreset, ThemeVars, WorkspaceThemeConfig } from './types'

export const COLOR_THEME_STYLE_ID = 'gs-color-theme'
const ROOT = ':root:root:root:root:root:root'

/** Couleurs indispensables : si un thème importé en oublie, on les déduit des autres. */
const COLOR_FALLBACKS: Array<[string, string]> = [
  ['card', 'background'],
  ['card-foreground', 'foreground'],
  ['popover', 'card'],
  ['popover-foreground', 'card-foreground'],
  ['primary-foreground', 'background'],
  ['secondary', 'muted'],
  ['secondary-foreground', 'foreground'],
  ['muted', 'secondary'],
  ['muted-foreground', 'foreground'],
  ['accent', 'secondary'],
  ['accent-foreground', 'foreground'],
  ['destructive', '#dc2626'],
  ['destructive-foreground', '#ffffff'],
  ['border', 'input'],
  ['input', 'border'],
  ['ring', 'primary'],
  ['sidebar', 'card'],
  ['sidebar-foreground', 'foreground'],
  ['sidebar-primary', 'primary'],
  ['sidebar-primary-foreground', 'primary-foreground'],
  ['sidebar-accent', 'accent'],
  ['sidebar-accent-foreground', 'accent-foreground'],
  ['sidebar-border', 'border'],
  ['sidebar-ring', 'ring'],
]

/** Les variables propres à un mode qu'un thème doit fournir, au minimum. */
const REQUIRED_COLORS = ['background', 'foreground', 'primary']

const SAFE_NAME = /^[a-z][a-z0-9-]{0,63}$/
const UNSAFE_VALUE = /[;{}<>\\]/

/**
 * Complète les couleurs manquantes d'un mode à partir des autres (sans jamais créer de boucle).
 * À défaut, les fonds doux (muted, accent…) et les bordures sont des teintes entre le fond et
 * le texte : jamais le texte pur, qui rendrait un survol ou une sélection illisible.
 */
export function completeColors(vars: ThemeVars, base?: ThemeVars): ThemeVars {
  const out: ThemeVars = { ...(base ?? {}), ...vars }
  const fg = out.foreground || '#000000'
  const bg = out.background || '#ffffff'
  const tint = (pct: number) => `color-mix(in oklab, ${fg} ${pct}%, ${bg})`
  const soft: Record<string, string> = {
    'muted-foreground': tint(62),
    secondary: tint(6),
    muted: tint(5),
    accent: tint(8),
    border: tint(14),
    input: tint(18),
  }
  for (const [name, from] of COLOR_FALLBACKS) {
    if (out[name]) continue
    if (from.startsWith('#')) out[name] = from
    else if (name === 'muted-foreground') out[name] = soft[name]
    else out[name] = out[from] || soft[name] || fg
  }
  return out
}

/** Garde seulement les déclarations sûres à écrire dans une feuille de style. */
function cleanVars(vars: ThemeVars | undefined): ThemeVars {
  const out: ThemeVars = {}
  for (const [k, v] of Object.entries(vars ?? {})) {
    const name = k.replace(/^--/, '').trim().toLowerCase()
    const value = String(v ?? '').trim()
    if (SAFE_NAME.test(name) && value && value.length <= 400 && !UNSAFE_VALUE.test(value)) out[name] = value
  }
  return out
}

/** Vérifie qu'un thème (importé) peut être appliqué ; renvoie le problème sinon. */
export function themeProblem(theme: Pick<ColorThemePreset, 'light'>): string | null {
  const light = cleanVars(theme.light)
  const missing = REQUIRED_COLORS.filter((k) => !light[k])
  return missing.length ? `missing: ${missing.join(', ')}` : null
}

function declarations(vars: ThemeVars): string {
  return Object.entries(vars)
    .map(([k, v]) => `  --${k}: ${v};`)
    .join('\n')
}

const mix = (a: string, pct: number, b: string) => `color-mix(in oklab, var(--${a}) ${pct}%, var(--${b}))`
const mixTo = (a: string, pct: number, color: string) => `color-mix(in oklab, var(--${a}) ${pct}%, ${color})`

/**
 * Anciens jetons dérivés des variables shadcn. Ils valent pour les deux modes : chaque
 * valeur part du fond (background) et du texte (foreground) du mode actif.
 */
function bridge(shared: ThemeVars): ThemeVars {
  const b: ThemeVars = {
    // Arrondis
    'app-radius-xs': 'max(0px, calc(var(--radius) - 6px))',
    'app-radius-sm': 'max(0px, calc(var(--radius) - 4px))',
    'app-radius-md': 'max(0px, calc(var(--radius) - 2px))',
    'app-radius-lg': 'var(--radius)',
    'app-radius-xl': 'calc(var(--radius) + 4px)',
    'td-radius-small': 'max(0px, calc(var(--radius) - 4px))',
    'td-radius-default': 'max(0px, calc(var(--radius) - 2px))',
    'td-radius-medium': 'var(--radius)',
    'td-radius-large': 'calc(var(--radius) + 2px)',
    'td-radius-extraLarge': 'calc(var(--radius) + 4px)',

    // Couleur principale et sa gamme (1 = la plus proche du fond, 10 = la plus proche du texte)
    'brand-main': 'var(--primary)',
    'td-brand-color': 'var(--primary)',
    'td-brand-color-hover': mix('primary', 85, 'background'),
    'td-brand-color-active': mix('primary', 85, 'foreground'),
    'td-brand-color-disabled': mix('primary', 40, 'background'),
    'td-brand-color-light': mix('primary', 10, 'background'),
    'td-brand-color-focus': mixTo('primary', 20, 'transparent'),
    'td-brand-color-1': mix('primary', 10, 'background'),
    'td-brand-color-2': mix('primary', 25, 'background'),
    'td-brand-color-3': mix('primary', 60, 'background'),
    'td-brand-color-4': mix('primary', 85, 'background'),
    'td-brand-color-5': 'var(--primary)',
    'td-brand-color-6': mix('primary', 85, 'foreground'),
    'td-brand-color-7': mix('primary', 70, 'foreground'),
    'td-brand-color-8': mix('primary', 55, 'foreground'),
    'td-brand-color-9': mix('primary', 40, 'foreground'),
    'td-brand-color-10': mix('primary', 25, 'foreground'),

    // Erreurs : couleur « destructive » du thème
    'td-error-color': 'var(--destructive)',
    'td-error-color-hover': mix('destructive', 85, 'background'),
    'td-error-color-active': mix('destructive', 85, 'foreground'),
    'td-error-color-focus': mix('destructive', 25, 'background'),
    'td-error-color-disabled': mix('destructive', 40, 'background'),
    'td-error-color-light': mix('destructive', 10, 'background'),
    'td-error-color-1': mix('destructive', 10, 'background'),
    'td-error-color-2': mix('destructive', 25, 'background'),
    'td-error-color-3': mix('destructive', 40, 'background'),
    'td-error-color-4': mix('destructive', 60, 'background'),
    'td-error-color-5': mix('destructive', 85, 'background'),
    'td-error-color-6': 'var(--destructive)',
    'td-error-color-7': mix('destructive', 85, 'foreground'),
    'td-error-color-8': mix('destructive', 70, 'foreground'),
    'td-error-color-9': mix('destructive', 55, 'foreground'),
    'td-error-color-10': mix('destructive', 40, 'foreground'),

    // Textes
    'td-text-color-primary': 'var(--foreground)',
    'td-text-color-secondary': 'var(--muted-foreground)',
    'td-text-color-placeholder': mix('muted-foreground', 70, 'background'),
    'td-text-color-disabled': mix('muted-foreground', 45, 'background'),
    'td-text-color-anti': 'var(--primary-foreground)',
    'td-text-color-brand': 'var(--primary)',
    'td-text-color-link': 'var(--primary)',
    'td-font-gray-1': 'var(--foreground)',
    'td-font-gray-2': 'var(--muted-foreground)',
    'td-font-gray-3': mix('muted-foreground', 70, 'background'),
    'td-font-gray-4': mix('muted-foreground', 45, 'background'),

    // Fonds et bordures
    'td-bg-color-page': 'var(--background)',
    'td-bg-color-container': 'var(--card)',
    'td-bg-color-container-select': 'var(--card)',
    'td-bg-color-container-hover': 'var(--accent)',
    'td-bg-color-container-active': mix('accent', 88, 'foreground'),
    'td-bg-color-secondarycontainer': 'var(--muted)',
    'td-bg-color-secondarycontainer-hover': 'var(--accent)',
    'td-bg-color-secondarycontainer-active': mix('accent', 88, 'foreground'),
    'td-bg-color-component': 'var(--secondary)',
    'td-bg-color-component-hover': mix('secondary', 90, 'foreground'),
    'td-bg-color-component-active': mix('secondary', 80, 'foreground'),
    'td-bg-color-component-disabled': 'var(--muted)',
    'td-bg-color-sidebar': 'var(--sidebar)',
    'td-bg-color-settings-modal': 'var(--sidebar)',
    'td-component-stroke': 'var(--border)',
    'td-component-border': 'var(--input)',
    'td-border-level-1-color': 'var(--border)',
    'td-border-level-2-color': 'var(--input)',
    'app-focus-border': 'var(--ring)',

    // Gris : du fond vers le texte
    ...Object.fromEntries(
      [4, 7, 10, 14, 22, 32, 42, 52, 62, 72, 80, 86, 91, 96].map((pct, i) => [
        `td-gray-color-${i + 1}`,
        mix('foreground', pct, 'background'),
      ]),
    ),
  }
  // Ombres : seulement si le thème en donne (sinon on garde celles d'origine).
  const s1 = shared['shadow-sm'] || shared['shadow-xs']
  const s2 = shared['shadow-md'] || shared['shadow']
  const s3 = shared['shadow-lg'] || shared['shadow-xl']
  if (s1) b['td-shadow-1'] = 'var(--shadow-sm, var(--shadow-xs))'
  if (s2) b['td-shadow-2'] = 'var(--shadow-md, var(--shadow))'
  if (s3) b['td-shadow-3'] = 'var(--shadow-lg, var(--shadow-xl))'
  return b
}

/** Textes « blancs » du sombre de l'ancien thème : ils suivent le texte du thème. */
const DARK_ONLY: ThemeVars = {
  'td-font-white-1': 'var(--foreground)',
  'td-font-white-2': 'var(--muted-foreground)',
  'td-font-white-3': mix('muted-foreground', 70, 'background'),
  'td-font-white-4': mix('muted-foreground', 45, 'background'),
}

/** Feuille de style complète d'un thème. */
export function buildThemeCss(theme: Pick<ColorThemePreset, 'theme' | 'light' | 'dark'>): string {
  const shared = cleanVars(theme.theme)
  const light = completeColors(cleanVars(theme.light))
  const darkSrc = cleanVars(theme.dark)
  const dark = Object.keys(darkSrc).length ? completeColors(darkSrc) : null
  // Variables communes d'abord ; une couleur de mode les remplace si elle existe aussi.
  // Les polices passent par --theme-font-* : useFont les reprend pour le choix « Système ».
  const sharedOut: ThemeVars = {}
  for (const [k, v] of Object.entries(shared)) {
    sharedOut[k.startsWith('font-') ? `theme-${k}` : k] = v
  }
  if (!sharedOut.radius) sharedOut.radius = '0.5rem'
  const base: ThemeVars = { ...sharedOut, ...light, ...bridge(shared) }
  let css = `${ROOT} {\n${declarations(base)}\n}\n`
  css += `${ROOT}[theme-mode="dark"] {\n${declarations({ ...(dark ?? {}), ...DARK_ONLY })}\n}\n`
  return css
}

/** Le thème à appliquer pour une configuration d'espace (ou le thème par défaut). */
export function resolveWorkspaceTheme(config: WorkspaceThemeConfig | null | undefined): ColorThemePreset {
  if (config?.preset_id === 'custom' && config.custom && !themeProblem(config.custom)) {
    return {
      id: 'custom',
      name: config.custom.name || 'Thème importé',
      theme: config.custom.theme ?? {},
      light: config.custom.light ?? {},
      dark: config.custom.dark ?? {},
    }
  }
  return findColorThemePreset(config?.preset_id ?? '') ?? findColorThemePreset(DEFAULT_COLOR_THEME_ID) ?? COLOR_THEME_PRESETS[0]
}

let appliedKey = ''

/** Injecte (ou remplace) le thème dans la page. */
export function applyColorTheme(theme: ColorThemePreset, doc: Document = document): void {
  const css = buildThemeCss(theme)
  const key = `${theme.id}\n${css}`
  let el = doc.getElementById(COLOR_THEME_STYLE_ID) as HTMLStyleElement | null
  if (el && appliedKey === key && el.parentNode === doc.head && el === doc.head.lastElementChild) return
  if (!el) {
    el = doc.createElement('style')
    el.id = COLOR_THEME_STYLE_ID
  }
  el.textContent = css
  el.dataset.themeId = theme.id
  // Toujours en dernier dans <head>, après les feuilles chargées plus tard par Vite.
  doc.head.appendChild(el)
  appliedKey = key
}

/** Applique le thème d'un espace (null = thème par défaut). */
export function applyWorkspaceTheme(config: WorkspaceThemeConfig | null | undefined): ColorThemePreset {
  const theme = resolveWorkspaceTheme(config)
  applyColorTheme(theme)
  return theme
}
