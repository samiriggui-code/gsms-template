/** Filtres de la page « Conversations », appliqués par l'API (GET /sessions) sur toutes les conversations. */
import type { SessionListFilters } from '@/api/chat'

export const CONVERSATION_PAGE_SIZE = 50

export type ConversationPeriod = 'all' | 'today' | 'week' | 'month' | 'older'

export const CONVERSATION_PERIODS: ConversationPeriod[] = ['all', 'today', 'week', 'month', 'older']

const DAY_MS = 24 * 60 * 60 * 1000

/** Bornes de dernière activité d'une période ; « older » reprend les conversations sorties de la barre (plus de 30 jours). */
export function periodBounds(period: ConversationPeriod, now = new Date()): Pick<SessionListFilters, 'activeFrom' | 'activeTo'> {
  const before = (days: number) => new Date(now.getTime() - days * DAY_MS).toISOString()
  switch (period) {
    case 'today':
      return { activeFrom: new Date(now.getFullYear(), now.getMonth(), now.getDate()).toISOString() }
    case 'week':
      return { activeFrom: before(7) }
    case 'month':
      return { activeFrom: before(30) }
    case 'older':
      return { activeTo: before(30) }
    default:
      return {}
  }
}

/** Filtres envoyés à l'API : les conversations sans aucun message ne sont jamais demandées. */
export function conversationListFilters(
  values: { query: string; assistant: string; period: ConversationPeriod },
  now = new Date(),
): SessionListFilters {
  return {
    hasMessages: true,
    keyword: values.query.trim() || undefined,
    assistantId: values.assistant || undefined,
    ...periodBounds(values.period, now),
  }
}

/** Identifiants conservés après un nouveau chargement : seule une ligne encore affichée reste cochée. */
export function keepSelected(selected: string[], rows: { id: string }[]): string[] {
  const shown = new Set(rows.map((r) => r.id))
  return selected.filter((id) => shown.has(id))
}
