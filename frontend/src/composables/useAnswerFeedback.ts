import { reactive } from 'vue'
import { listMyRatings, removeAnswerRating, rateAnswer, type FeedbackInput, type MessageFeedback } from '@/api/messageFeedback'

// The caller's ratings, per conversation, loaded once and shared by every
// answer toolbar of that conversation.
interface SessionRatings {
  loaded: boolean
  loading?: Promise<void>
  byMessage: Record<string, MessageFeedback>
}

const cache = reactive<Record<string, SessionRatings>>({})

function entry(sessionId: string): SessionRatings {
  if (!cache[sessionId]) cache[sessionId] = { loaded: false, byMessage: {} }
  return cache[sessionId]
}

export function useAnswerFeedback(sessionId: () => string) {
  const ensureLoaded = () => {
    const id = sessionId()
    if (!id) return Promise.resolve()
    const e = entry(id)
    if (e.loaded) return Promise.resolve()
    if (!e.loading) {
      e.loading = listMyRatings(id)
        .then((res) => {
          for (const fb of res?.data || []) e.byMessage[fb.message_id] = fb
          e.loaded = true
        })
        .catch(() => {
          // A conversation the ratings cannot be read for shows no rating.
          e.loaded = true
        })
        .finally(() => { e.loading = undefined })
    }
    return e.loading
  }

  const ratingOf = (messageId: string): MessageFeedback | undefined => {
    const id = sessionId()
    return id ? cache[id]?.byMessage[messageId] : undefined
  }

  const rate = async (messageId: string, input: FeedbackInput) => {
    const res = await rateAnswer(sessionId(), messageId, input)
    if (res?.data) entry(sessionId()).byMessage[messageId] = res.data
    return res?.data
  }

  const remove = async (messageId: string) => {
    await removeAnswerRating(sessionId(), messageId)
    delete entry(sessionId()).byMessage[messageId]
  }

  return { ensureLoaded, ratingOf, rate, remove }
}
