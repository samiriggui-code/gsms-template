import { onBeforeUnmount, ref } from 'vue'
import { getVoiceStatus, speakText, transcribeDictation, type VoiceStatus } from '@/api/voice'

// Workspace voice status, shared by every chat component. Reloaded at most
// once a minute so a settings change shows up without a page reload.
const status = ref<VoiceStatus | null>(null)
let loadedAt = 0
let pending: Promise<VoiceStatus | null> | null = null
const STATUS_TTL_MS = 60_000

export function loadVoiceStatus(force = false): Promise<VoiceStatus | null> {
  if (!force && status.value && Date.now() - loadedAt < STATUS_TTL_MS) return Promise.resolve(status.value)
  if (pending) return pending
  pending = getVoiceStatus()
    .then((res) => {
      status.value = res.data || null
      loadedAt = Date.now()
      return status.value
    })
    .catch(() => {
      status.value = null
      return null
    })
    .finally(() => {
      pending = null
    })
  return pending
}

// One answer plays at a time: starting another stops the current one.
const playingKey = ref<string | null>(null)
const loadingKey = ref<string | null>(null)
let audio: HTMLAudioElement | null = null
let audioURL = ''
// Answers already read aloud automatically, so a re-render does not read
// them twice.
const autoReadKeys = new Set<string>()

// Every speak() call takes a new number; stopping or starting another one
// moves it on, so a reply that arrives late is dropped instead of played.
let generation = 0

export function stopSpeaking() {
  generation += 1
  loadingKey.value = null
  if (audio) {
    audio.pause()
    audio.src = ''
    audio = null
  }
  if (audioURL) {
    URL.revokeObjectURL(audioURL)
    audioURL = ''
  }
  playingKey.value = null
}

export async function speak(key: string, text: string): Promise<void> {
  stopSpeaking()
  const mine = generation
  loadingKey.value = key
  try {
    const blob = await speakText(text)
    if (mine !== generation) return
    loadingKey.value = null
    audioURL = URL.createObjectURL(blob)
    audio = new Audio(audioURL)
    audio.onended = () => {
      if (mine === generation) stopSpeaking()
    }
    playingKey.value = key
    await audio.play()
  } catch (error) {
    // A stale request was stopped or replaced: its failure is nobody's.
    if (mine !== generation) return
    stopSpeaking()
    throw error
  }
}

// markAutoRead returns true the first time an answer is offered for
// automatic reading.
export function markAutoRead(key: string): boolean {
  if (autoReadKeys.has(key)) return false
  autoReadKeys.add(key)
  return true
}

export function useVoiceStatus() {
  void loadVoiceStatus()
  return { status, playingKey, loadingKey }
}

// Picks a recording format the browser can produce and the vendors accept.
function recorderMimeType(): string {
  const candidates = ['audio/webm;codecs=opus', 'audio/webm', 'audio/ogg;codecs=opus', 'audio/mp4']
  for (const type of candidates) {
    if (typeof MediaRecorder !== 'undefined' && MediaRecorder.isTypeSupported?.(type)) return type
  }
  return ''
}

function extensionFor(mime: string): string {
  if (mime.includes('ogg')) return 'ogg'
  if (mime.includes('mp4')) return 'm4a'
  return 'webm'
}

export type DictationError = 'unsupported' | 'denied' | 'tooLarge' | 'failed'

// useDictation records from the microphone and transcribes on stop. The
// stream is released as soon as recording ends.
export function useDictation(onText: (text: string) => void, onError: (code: DictationError, message?: string) => void) {
  const recording = ref(false)
  const transcribing = ref(false)
  let recorder: MediaRecorder | null = null
  let stream: MediaStream | null = null
  let chunks: Blob[] = []

  const release = () => {
    stream?.getTracks().forEach((track) => track.stop())
    stream = null
    recorder = null
  }

  const start = async () => {
    if (recording.value || transcribing.value) return
    if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
      onError('unsupported')
      return
    }
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    } catch {
      onError('denied')
      return
    }
    const mime = recorderMimeType()
    recorder = mime ? new MediaRecorder(stream, { mimeType: mime }) : new MediaRecorder(stream)
    chunks = []
    recorder.ondataavailable = (event) => {
      if (event.data.size > 0) chunks.push(event.data)
    }
    recorder.onstop = async () => {
      const type = recorder?.mimeType || mime || 'audio/webm'
      release()
      recording.value = false
      const blob = new Blob(chunks, { type })
      chunks = []
      if (blob.size === 0) return
      const max = status.value?.max_audio_bytes || 10 * 1024 * 1024
      if (blob.size > max) {
        onError('tooLarge')
        return
      }
      transcribing.value = true
      try {
        const text = await transcribeDictation(blob, `dictation.${extensionFor(type)}`)
        if (text.trim()) onText(text.trim())
      } catch (error: any) {
        onError('failed', error?.message)
      } finally {
        transcribing.value = false
      }
    }
    recorder.start()
    recording.value = true
  }

  const stop = () => {
    if (recorder && recorder.state !== 'inactive') recorder.stop()
  }

  // Leaving the page while recording drops the recording.
  onBeforeUnmount(() => {
    if (recorder && recorder.state !== 'inactive') {
      recorder.onstop = null
      recorder.stop()
    }
    release()
  })

  return { recording, transcribing, start, stop }
}
