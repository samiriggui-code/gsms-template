import { get, post } from '@/utils/request'

// VoiceStatus is what the chat may offer in the current workspace: a feature
// is available when the workspace turned it on and a model of its type is
// usable.
export interface VoiceStatus {
  dictation: boolean
  read_aloud: boolean
  auto_read: boolean
  language?: string
  max_audio_bytes: number
}

export function getVoiceStatus() {
  return get<{ success: boolean; data: VoiceStatus }>('/api/v1/voice/status')
}

// transcribeDictation sends one recording and returns its text.
export async function transcribeDictation(audio: Blob, fileName: string): Promise<string> {
  const form = new FormData()
  form.append('audio', audio, fileName)
  const res = await post<{ success: boolean; data: { text: string } }>('/api/v1/voice/transcriptions', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    timeout: 120000,
  })
  return res.data?.text || ''
}

// speakText returns the audio of one answer read aloud.
export function speakText(text: string): Promise<Blob> {
  return post<Blob>('/api/v1/voice/speech', { text }, { responseType: 'blob', timeout: 120000 }) as unknown as Promise<Blob>
}

// previewVoice reads a sample sentence with the given voice (empty: the model's default voice), before it is saved.
export function previewVoice(voice: string): Promise<Blob> {
  return post<Blob>('/api/v1/voice/preview', { voice }, { responseType: 'blob', timeout: 60000 }) as unknown as Promise<Blob>
}
