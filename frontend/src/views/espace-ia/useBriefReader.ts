/**
 * Lecteur des briefs : « Lire » sur une notification de brief prêt lit à voix haute la réponse de
 * l'exécution, pendant que la conversation s'ouvre avec le texte. Un seul lecteur pour toute l'application,
 * commandé par la barre BriefReaderBar (pause, reprise, arrêt).
 *
 * La lecture ne démarre que depuis un clic : listenToBrief() doit être appelée dans le gestionnaire du clic,
 * pour que le lecteur audio soit débloqué par ce geste (Safari ne joue qu'un élément déjà lancé par un geste).
 * Si le navigateur refuse quand même, l'état passe à « blocked » et la barre propose « Écouter le brief ».
 *
 * Le texte est nettoyé comme dans la conversation vocale (speechText) et découpé en morceaux pour que la voix
 * démarre vite ; la prononciation est corrigée par le serveur (POST /api/v1/voice/speech).
 */
import { readonly, ref } from 'vue'
import { getMessageList } from '@/api/chat/index'
import { speakText } from '@/api/voice'
import { stopSpeaking } from '@/composables/useVoice'
import { speechText, splitSpeech } from '@/composables/voiceConversation'
import {
  briefReaderNext,
  briefText,
  playbackRefused,
  type BriefReaderEvent,
  type BriefReaderState,
  type BriefTarget,
} from './briefs'

const state = ref<BriefReaderState>('idle')
const title = ref('')
const sessionId = ref('')
const caption = ref('')
const errorCode = ref<'' | 'empty' | 'failed'>('')

// Une petite séquence muette, jouée dans le clic pour débloquer l'élément audio.
const SILENT_WAV = 'data:audio/wav;base64,UklGRiQAAABXQVZFZm10IBAAAAABAAEAQB8AAIA+AAACABAAZGF0YQAAAAA='

let player: HTMLAudioElement | null = null
let playerURL = ''
let gen = 0
let pieces: string[] = []
let index = 0
let endCurrent: (() => void) | null = null

function dispatch(event: BriefReaderEvent) {
  const next = briefReaderNext(state.value, event)
  if (next) state.value = next
}

function ensurePlayer(): HTMLAudioElement | null {
  if (typeof Audio === 'undefined') return null
  if (!player) player = new Audio()
  return player
}

function unlockPlayer() {
  const p = ensurePlayer()
  if (!p) return
  try {
    p.src = SILENT_WAV
    void p.play().catch(() => undefined)
  } catch {
    // Rien : la lecture réelle dira si le navigateur refuse.
  }
}

function releaseAudio() {
  if (player) {
    player.onended = null
    player.onerror = null
    player.pause()
    player.removeAttribute('src')
  }
  if (playerURL) {
    URL.revokeObjectURL(playerURL)
    playerURL = ''
  }
  const end = endCurrent
  endCurrent = null
  end?.()
}

function fetchPiece(text: string): Promise<Blob> {
  const p = speakText(text)
  p.catch(() => undefined)
  return p
}

function playBlob(blob: Blob, mine: number): Promise<void> {
  return new Promise((resolve, reject) => {
    const p = ensurePlayer()
    if (!p) {
      reject(new Error('no audio'))
      return
    }
    if (playerURL) URL.revokeObjectURL(playerURL)
    playerURL = URL.createObjectURL(blob)
    endCurrent = resolve
    p.onended = () => {
      endCurrent = null
      resolve()
    }
    p.onerror = () => {
      endCurrent = null
      reject(new Error('playback'))
    }
    p.src = playerURL
    p.play().then(() => {
      if (mine === gen) dispatch({ type: 'PLAYING' })
    }).catch((error) => {
      endCurrent = null
      reject(error)
    })
  })
}

async function playFrom(mine: number) {
  if (!pieces.length) {
    dispatch({ type: 'ENDED' })
    return
  }
  let next: Promise<Blob> | null = fetchPiece(pieces[index])
  for (; index < pieces.length; index++) {
    let blob: Blob
    try {
      blob = await next!
    } catch {
      if (mine !== gen) return
      errorCode.value = 'failed'
      dispatch({ type: 'FAILED' })
      return
    }
    if (mine !== gen) return
    next = index + 1 < pieces.length ? fetchPiece(pieces[index + 1]) : null
    caption.value = pieces[index]
    try {
      await playBlob(blob, mine)
    } catch (error) {
      if (mine !== gen) return
      if (playbackRefused(error)) {
        dispatch({ type: 'REFUSED' })
        return
      }
      errorCode.value = 'failed'
      dispatch({ type: 'FAILED' })
      return
    }
    if (mine !== gen) return
  }
  caption.value = ''
  dispatch({ type: 'ENDED' })
}

/**
 * Lit le brief de target. À appeler directement dans le gestionnaire d'un clic.
 * @param name nom de l'automatisation, affiché dans la barre de lecture.
 */
export async function listenToBrief(target: BriefTarget, name: string): Promise<void> {
  unlockPlayer()
  stopSpeaking()
  gen += 1
  releaseAudio()
  const mine = gen
  title.value = name
  sessionId.value = target.sessionId
  caption.value = ''
  errorCode.value = ''
  pieces = []
  index = 0
  dispatch({ type: 'START' })
  let text = ''
  try {
    const res: any = await getMessageList({ session_id: target.sessionId, limit: 20, created_at: '' })
    text = briefText(res?.data)
  } catch {
    if (mine !== gen) return
    errorCode.value = 'failed'
    dispatch({ type: 'FAILED' })
    return
  }
  if (mine !== gen) return
  pieces = splitSpeech(speechText(text))
  if (!pieces.length) {
    errorCode.value = 'empty'
    dispatch({ type: 'FAILED' })
    return
  }
  await playFrom(mine)
}

/** Pause, depuis la barre. */
export function pauseBrief() {
  if (state.value !== 'playing' || !player) return
  player.pause()
  dispatch({ type: 'PAUSE' })
}

/** Reprise d'une pause, ou lecture refusée relancée par un clic (« Écouter le brief »). */
export function resumeBrief() {
  if (state.value === 'paused' && player) {
    dispatch({ type: 'RESUME' })
    const mine = gen
    player.play().then(() => {
      if (mine === gen) dispatch({ type: 'PLAYING' })
    }).catch((error) => {
      if (mine !== gen) return
      dispatch(playbackRefused(error) ? { type: 'REFUSED' } : { type: 'FAILED' })
    })
    return
  }
  if (state.value === 'blocked') {
    unlockPlayer()
    gen += 1
    releaseAudio()
    dispatch({ type: 'RESUME' })
    void playFrom(gen)
  }
}

/** Arrêt : plus rien ne joue, la barre disparaît. */
export function stopBrief() {
  gen += 1
  releaseAudio()
  pieces = []
  index = 0
  caption.value = ''
  errorCode.value = ''
  dispatch({ type: 'STOP' })
}

export function useBriefReader() {
  return {
    state: readonly(state),
    title: readonly(title),
    sessionId: readonly(sessionId),
    caption: readonly(caption),
    errorCode: readonly(errorCode),
  }
}
