/**
 * Mise en forme des réponses de l'API pour l'affichage (composants de page réutilisables).
 * Rien ici ne décide : états, refus et capacités viennent de l'API ; on ne fait que les présenter.
 * Textes : clés i18n pageKit.commun.*, pageKit.etats.*.
 */
import i18n from '@/i18n'

const t = (key: string, named?: Record<string, unknown>) => (named ? i18n.global.t(key, named) : i18n.global.t(key))
const te = (key: string) => i18n.global.te(key) || i18n.global.te(key, 'en-US')

/** 12/09/2026 */
export function fmtDate(value: string | null | undefined): string {
  if (!value) return '—'
  const d = new Date(value.length === 10 ? `${value}T00:00:00` : value)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleDateString(i18n.global.locale.value, { day: '2-digit', month: '2-digit', year: 'numeric' })
}

/** 12/09/2026 14:05 */
export function fmtDateTime(value: string | null | undefined): string {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  const loc = i18n.global.locale.value
  return `${d.toLocaleDateString(loc)} ${d.toLocaleTimeString(loc, { hour: '2-digit', minute: '2-digit' })}`
}

/** Libellé d'un code d'état renvoyé par l'API (pageKit.etats.<CODE>) ; sinon, le code mis en forme. */
export function stateLabel(code: string | null | undefined): string {
  if (!code) return '—'
  const key = `pageKit.etats.${code}`
  return te(key) ? t(key) : code.charAt(0) + code.slice(1).toLowerCase().replace(/_/g, ' ')
}

export { stateTheme, stateTone, stateTag, registerStateThemes, detailLines } from './states'
export type { TagTheme, StateTone } from './states'
import { detailLines } from './states'

export interface Refusal {
  status: number
  title: string
  message: string
  details: string[]
}

/** Erreur rejetée par utils/request.ts ({ status, message, details? }), ou pas de réponse du serveur (status 0). */
function apiError(err: unknown): { status: number; message: string; details: unknown } | null {
  if (!err || typeof err !== 'object') return null
  const e = err as { status?: unknown; message?: unknown; details?: unknown }
  if (typeof e.status !== 'number') return null
  return { status: e.status, message: typeof e.message === 'string' ? e.message : '', details: e.details }
}

/** Refus de l'API prêt à afficher : 403 (droit), 404, 409 (politique et ses détails), 422… */
export function toRefusal(err: unknown): Refusal {
  const api = apiError(err)
  if (api) {
    const s = api.status
    let key = 'erreur'
    if (s === 0) key = 'apiMuette'
    else if (s === 403) key = 'accesRefuse'
    else if (s === 404) key = 'introuvable'
    else if (s === 409) key = 'actionRefusee'
    else if (s === 422) key = 'saisieIncomplete'
    else if (s >= 500) key = 'serveur'
    return { status: s, title: t(`pageKit.commun.refus.${key}`), message: api.message, details: detailLines(api.details) }
  }
  return { status: -1, title: t('pageKit.commun.refus.erreur'), message: err instanceof Error ? err.message : String(err), details: [] }
}

/** Une ligne, pour un message flottant. */
export function refusalText(err: unknown): string {
  const r = toRefusal(err)
  return [r.message, ...r.details].join(' — ')
}
