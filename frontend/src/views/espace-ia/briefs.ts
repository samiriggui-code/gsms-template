/**
 * Briefs annoncés : une automatisation dont l'option « Annoncer à voix haute » est active envoie, à chaque
 * exécution réussie, une notification « automation.brief_ready » dont le lien ouvre la conversation de
 * l'exécution (internal/application/service/automation_briefs.go).
 *
 * Ce module ne contient que des fonctions pures, testées avec tsx --test : quelle notification est un brief,
 * où elle mène, quel texte lire, et l'état du lecteur. Aucune lecture ne démarre sans un clic de la personne.
 */

/** Genre de notification d'un brief prêt (types.NotificationAutomationBriefReady). */
export const BRIEF_READY_KIND = 'automation.brief_ready'

export interface BriefNotificationLike {
  kind: string
  link: string
  title?: string
}

export interface BriefTarget {
  /** Conversation de l'exécution, où le brief est affiché. */
  sessionId: string
  /** Exécution, si le lien la nomme. */
  runId: string
  /** Route de l'application à ouvrir. */
  path: string
}

const CHAT_LINK = /^\/platform\/chat\/([^/?#]+)(?:\?([^#]*))?$/

/** Le brief qu'une notification annonce ; null pour toute autre notification ou un lien inattendu. */
export function briefTarget(n: BriefNotificationLike | null | undefined): BriefTarget | null {
  if (!n || n.kind !== BRIEF_READY_KIND || typeof n.link !== 'string') return null
  const m = CHAT_LINK.exec(n.link)
  if (!m) return null
  let sessionId = ''
  try {
    sessionId = decodeURIComponent(m[1])
  } catch {
    return null
  }
  if (!sessionId) return null
  const runId = new URLSearchParams(m[2] ?? '').get('run') ?? ''
  return { sessionId, runId, path: `/platform/chat/${encodeURIComponent(sessionId)}` }
}

/** Ce qu'une notification propose : l'ouvrir toujours, la faire lire seulement si c'est un brief. */
export interface NotificationActions {
  open: string
  listen: BriefTarget | null
}

export function notificationActions(n: BriefNotificationLike): NotificationActions {
  const listen = briefTarget(n)
  return { open: listen ? listen.path : n.link, listen }
}

export interface MessageLike {
  role?: string
  content?: string
  is_completed?: boolean
}

/** Texte du brief : la dernière réponse de l'assistant non vide de la conversation de l'exécution. */
export function briefText(messages: readonly MessageLike[] | null | undefined): string {
  if (!Array.isArray(messages)) return ''
  for (let i = messages.length - 1; i >= 0; i--) {
    const m = messages[i]
    if (m?.role === 'assistant' && typeof m.content === 'string' && m.content.trim()) return m.content
  }
  return ''
}

// ── Lecteur ─────────────────────────────────────────────────────────────────────

/**
 * idle : rien ; loading : texte ou voix en préparation ; playing / paused ; blocked : le navigateur a refusé
 * de jouer sans geste, un bouton « Écouter le brief » le propose ; error : lecture impossible.
 */
export type BriefReaderState = 'idle' | 'loading' | 'playing' | 'paused' | 'blocked' | 'error'

export type BriefReaderEvent =
  | { type: 'START' }
  | { type: 'PLAYING' }
  | { type: 'PAUSE' }
  | { type: 'RESUME' }
  | { type: 'REFUSED' }
  | { type: 'FAILED' }
  | { type: 'ENDED' }
  | { type: 'STOP' }

/** État suivant du lecteur ; null quand l'événement ne s'applique pas à cet état. */
export function briefReaderNext(state: BriefReaderState, event: BriefReaderEvent): BriefReaderState | null {
  switch (event.type) {
    case 'START':
      return 'loading'
    case 'STOP':
      return state === 'idle' ? null : 'idle'
    case 'PLAYING':
      return state === 'loading' || state === 'blocked' || state === 'paused' || state === 'playing' ? 'playing' : null
    case 'PAUSE':
      return state === 'playing' ? 'paused' : null
    case 'RESUME':
      // Reprendre une pause, ou rejouer ce que le navigateur avait refusé : toujours depuis un clic.
      return state === 'paused' || state === 'blocked' ? 'loading' : null
    case 'REFUSED':
      return state === 'loading' || state === 'playing' ? 'blocked' : null
    case 'FAILED':
      return state === 'idle' ? null : 'error'
    case 'ENDED':
      return state === 'playing' || state === 'loading' ? 'idle' : null
  }
  return null
}

/** Une erreur de lecture qui veut dire « il faut un geste de la personne » (règle de lecture automatique). */
export function playbackRefused(error: unknown): boolean {
  return !!error && typeof error === 'object' && (error as { name?: string }).name === 'NotAllowedError'
}
