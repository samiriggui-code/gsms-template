/**
 * Lit un thème copié depuis tweakcn (https://tweakcn.com) ou tout thème shadcn :
 * - le CSS de l'onglet « Code » (:root { --background: …; } .dark { … }) ;
 * - le JSON du registre (https://tweakcn.com/r/themes/<id>.json : cssVars.theme / light / dark).
 * Renvoie null si rien d'exploitable n'est trouvé.
 */
import type { ThemeVars } from './types'

export interface ParsedTheme {
  name: string
  theme: ThemeVars
  light: ThemeVars
  dark: ThemeVars
}

/** Variables qui ne dépendent pas du mode (rangées dans « theme »). */
const SHARED = new Set(['radius', 'font-sans', 'font-serif', 'font-mono', 'letter-spacing', 'spacing', 'tracking-normal'])
const isShared = (name: string) => SHARED.has(name) || name.startsWith('shadow')

function split(vars: Record<string, unknown>, mode: 'light' | 'dark', out: ParsedTheme) {
  for (const [rawName, rawValue] of Object.entries(vars)) {
    if (typeof rawValue !== 'string') continue
    const name = rawName.replace(/^--/, '').trim().toLowerCase()
    const value = rawValue.trim()
    if (!name || !value) continue
    if (isShared(name)) {
      if (mode === 'light' && !out.theme[name]) out.theme[name] = value
    } else {
      out[mode][name] = value
    }
  }
}

function fromJson(text: string): ParsedTheme | null {
  let data: any
  try {
    data = JSON.parse(text)
  } catch {
    return null
  }
  const vars = data?.cssVars ?? data
  if (!vars || typeof vars !== 'object' || !vars.light) return null
  const out: ParsedTheme = { name: String(data?.title || data?.name || ''), theme: {}, light: {}, dark: {} }
  if (vars.theme && typeof vars.theme === 'object') split(vars.theme, 'light', out)
  split(vars.light, 'light', out)
  if (vars.dark && typeof vars.dark === 'object') split(vars.dark, 'dark', out)
  return out
}

function fromCss(text: string): ParsedTheme | null {
  const out: ParsedTheme = { name: '', theme: {}, light: {}, dark: {} }
  const blocks = text.matchAll(/(:root|\.dark)\s*\{([^{}]*)\}/g)
  let found = false
  for (const [, selector, body] of blocks) {
    const vars: Record<string, string> = {}
    for (const [, name, value] of body.matchAll(/--([a-zA-Z0-9-]+)\s*:\s*([^;]+);?/g)) vars[name] = value
    split(vars, selector === '.dark' ? 'dark' : 'light', out)
    found = true
  }
  return found ? out : null
}

export function parseTweakcnTheme(text: string): ParsedTheme | null {
  const trimmed = text.trim()
  if (!trimmed) return null
  const parsed = trimmed.startsWith('{') ? fromJson(trimmed) : fromCss(trimmed)
  if (!parsed || !parsed.light.background || !parsed.light.primary) return null
  return parsed
}

/** Adresse du registre tweakcn pour un lien de thème (…/themes/<id>), sinon null. */
export function tweakcnRegistryUrl(input: string): string | null {
  const m = input.trim().match(/^https:\/\/tweakcn\.com\/(?:r\/)?themes\/([A-Za-z0-9_-]+)(?:\.json)?(?:[?#].*)?$/)
  return m ? `https://tweakcn.com/r/themes/${m[1]}.json` : null
}
