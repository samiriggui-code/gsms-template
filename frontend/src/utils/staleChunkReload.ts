/**
 * After a deployment the hashed JS / CSS files change name. A tab opened before it
 * still asks for the old names when it lazily loads a page: the server answers 404
 * and the page shows without styles. When that happens, reload once on the page the
 * user was going to; a short guard stops a reload loop if the new files are missing too.
 */
import type { Router } from 'vue-router'

const GUARD_KEY = 'gs-stale-chunk-reload-at'
const GUARD_MS = 30_000

const STALE_CHUNK_MESSAGES = [
  'Failed to fetch dynamically imported module', // Chromium
  'Importing a module script failed', // Safari
  'error loading dynamically imported module', // Firefox
  'Unable to preload CSS',
]

export function isStaleChunkError(error: unknown): boolean {
  const message = error instanceof Error ? error.message : String(error ?? '')
  return STALE_CHUNK_MESSAGES.some((m) => message.includes(m))
}

/** Reloads the page at `target` unless a reload already happened in the last 30 s. */
export function reloadForStaleChunks(target?: string, storage: Storage | null = safeSession()): boolean {
  const now = Date.now()
  try {
    const last = Number(storage?.getItem(GUARD_KEY) || 0)
    if (now - last < GUARD_MS) return false
    storage?.setItem(GUARD_KEY, String(now))
  } catch {
    /* storage unavailable: still reload once */
  }
  if (target) window.location.assign(target)
  else window.location.reload()
  return true
}

function safeSession(): Storage | null {
  try {
    return window.sessionStorage
  } catch {
    return null
  }
}

export function installStaleChunkReload(router: Router) {
  // Vite's event when a preloaded chunk or stylesheet fails to load.
  window.addEventListener('vite:preloadError', (event) => {
    if (reloadForStaleChunks()) event.preventDefault()
  })
  router.onError((error, to) => {
    if (isStaleChunkError(error)) reloadForStaleChunks(to?.fullPath ? router.resolve(to.fullPath).href : undefined)
  })
}
