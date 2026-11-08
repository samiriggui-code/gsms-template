// Liste courte de la barre latérale : épinglées, puis les 8 dernières conversations web actives.
// Les dossiers de canaux (IM, widget, API) gardent leur propre liste complète, paginée au défilement.

import type { SessionForGrouping } from './sessionGrouping'
import { bucketHasMore, isChannelBucket, type SidebarSessionBucket } from './sessionSidebarBuckets'

export const SIDEBAR_RECENT_LIMIT = 8
export const SIDEBAR_RECENT_WINDOW_DAYS = 30

const WINDOW_MS = SIDEBAR_RECENT_WINDOW_DAYS * 24 * 60 * 60 * 1000

interface SelectionOptions {
  currentId?: string
  now?: number
}

/** Dernière activité connue ; une ligne sans date vient d'être créée côté navigateur. */
function activityTime(session: SessionForGrouping, now: number): number {
  const parsed = Date.parse(session.updated_at || session.created_at || '')
  return Number.isNaN(parsed) ? now : parsed
}

function isRecent(session: SessionForGrouping, now: number): boolean {
  return activityTime(session, now) >= now - WINDOW_MS
}

/** Seuls les dossiers de canaux chargent la suite au défilement. */
export function bucketAutoPaginates(bucket: SidebarSessionBucket): boolean {
  return isChannelBucket(bucket)
}

/** La barre ne demande au serveur que des conversations web ayant au moins un message. */
export function sidebarBucketListFilters(bucket: SidebarSessionBucket): { hasMessages: boolean } | undefined {
  return bucket.kind === 'web' ? { hasMessages: true } : undefined
}

/**
 * Lignes affichées pour le dossier web : toutes les épinglées, les 8 dernières actives depuis 30 jours, et la
 * conversation ouverte même hors de ce lot. Ne change rien aux données : le reste est dans la page « Conversations ».
 */
export function selectSidebarWebSessions<T extends SessionForGrouping>(
  items: T[],
  { currentId, now = Date.now() }: SelectionOptions = {},
): T[] {
  const pinned = items.filter((s) => s.is_pinned)
  const recent = items
    .filter((s) => !s.is_pinned && isRecent(s, now))
    .sort((a, b) => activityTime(b, now) - activityTime(a, now))
    .slice(0, SIDEBAR_RECENT_LIMIT)
  const selected = [...pinned, ...recent]
  if (currentId && !selected.some((s) => s.id === currentId)) {
    const current = items.find((s) => s.id === currentId)
    if (current) selected.push(current)
  }
  return selected
}

/** Lignes de la barre pour le dossier actif : la sélection courte pour le web, tout pour les canaux. */
export function visibleSidebarItems(
  bucket: SidebarSessionBucket,
  options: SelectionOptions = {},
): SessionForGrouping[] {
  return bucket.kind === 'web' ? selectSidebarWebSessions(bucket.items, options) : bucket.items
}

/**
 * Faut-il charger une page de plus pour remplir le lot ? Le serveur classe les épinglées d'abord, puis par activité
 * décroissante : on s'arrête dès que le lot est plein ou qu'une ligne non épinglée dépasse les 30 jours.
 */
export function webBucketNeedsMoreRecent(bucket: SidebarSessionBucket, now = Date.now()): boolean {
  if (!bucket.loaded || !bucketHasMore(bucket)) return false
  const recentCount = bucket.items.filter((s) => !s.is_pinned && isRecent(s, now)).length
  if (recentCount >= SIDEBAR_RECENT_LIMIT) return false
  const last = bucket.items[bucket.items.length - 1]
  return !last || Boolean(last.is_pinned) || isRecent(last, now)
}
