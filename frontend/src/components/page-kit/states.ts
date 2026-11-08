/** États et détails de refus : fonctions pures, sans dépendance à l'interface. */

export type TagTheme = 'default' | 'primary' | 'success' | 'warning' | 'danger'

/** Couleur d'affichage d'un état (présentation seulement). Une appli ajoute ses codes avec registerStateThemes. */
const THEMES: Record<string, TagTheme> = {
  FAIT: 'success', TERMINE: 'success', VALIDE: 'success', OK: 'success',
  EN_COURS: 'primary',
  EN_ATTENTE: 'warning', A_VALIDER: 'warning', A_FAIRE: 'warning',
  EN_RETARD: 'danger', REJETE: 'danger', ANNULE: 'danger', ECHEC: 'danger',
}

/** Ajoute des codes d'état propres à une appli. À appeler au démarrage. */
export function registerStateThemes(themes: Record<string, TagTheme>): void {
  Object.assign(THEMES, themes)
}

export function stateTheme(code: string | null | undefined): TagTheme {
  return (code && THEMES[code]) || 'default'
}

/**
 * Lecture sobre d'un état : `ok` (vert), `alert` (rouge), `pending` (état intermédiaire) ou `neutral`. Seuls `ok` et
 * `alert` sont colorés ; `pending` se distingue du neutre par un contour gris, jamais par une couleur.
 */
export type StateTone = 'ok' | 'alert' | 'pending' | 'neutral'

export function stateTone(code: string | null | undefined): StateTone {
  const theme = stateTheme(code)
  if (theme === 'success') return 'ok'
  if (theme === 'danger') return 'alert'
  if (theme === 'warning') return 'pending'
  return 'neutral'
}

/** Thème et variante d'une étiquette `t-tag` d'état : vert, rouge, ou gris (contour pour un état intermédiaire). */
export function stateTag(code: string | null | undefined): { theme: 'success' | 'danger' | 'default'; variant: 'light' | 'light-outline' } {
  const tone = stateTone(code)
  if (tone === 'ok') return { theme: 'success', variant: 'light' }
  if (tone === 'alert') return { theme: 'danger', variant: 'light' }
  return { theme: 'default', variant: tone === 'pending' ? 'light-outline' : 'light' }
}

/** Un détail de refus (chaîne ou objet) en une ligne lisible. */
function detailLine(d: unknown): string {
  if (d === null || d === undefined) return ''
  if (typeof d === 'string') return d
  if (typeof d === 'object') {
    // Détail motivé de l'API ({code, message, …}) : son message suffit, il est déjà rédigé pour l'utilisateur.
    const message = (d as { message?: unknown }).message
    if (typeof message === 'string' && message.trim()) return message
    return Object.entries(d as Record<string, unknown>)
      .filter(([, v]) => v !== null && v !== undefined && v !== '')
      .map(([k, v]) => `${k.replace(/_/g, ' ')} : ${Array.isArray(v) ? v.join(', ') : typeof v === 'object' ? JSON.stringify(v) : String(v)}`)
      .join(' · ')
  }
  return String(d)
}

export function detailLines(details: unknown): string[] {
  if (details === null || details === undefined) return []
  return (Array.isArray(details) ? details : [details]).map(detailLine).filter(Boolean)
}
