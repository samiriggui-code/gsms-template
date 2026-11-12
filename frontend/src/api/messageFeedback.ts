import { del, get, post, put } from '@/utils/request'
import { feedbackQuery, type FeedbackFilter, type FeedbackInput, type FeedbackPage, type FeedbackStatus, type MessageFeedback } from '@/config/messageFeedback'

export * from '@/config/messageFeedback'

const enc = encodeURIComponent

export function rateAnswer(sessionId: string, messageId: string, input: FeedbackInput) {
  return put<{ success: boolean; data: MessageFeedback }>(
    `/api/v1/sessions/${enc(sessionId)}/messages/${enc(messageId)}/feedback`, input)
}

export function removeAnswerRating(sessionId: string, messageId: string) {
  return del<{ success: boolean }>(`/api/v1/sessions/${enc(sessionId)}/messages/${enc(messageId)}/feedback`)
}

export function listMyRatings(sessionId: string) {
  return get<{ success: boolean; data: MessageFeedback[] }>(`/api/v1/sessions/${enc(sessionId)}/feedback`)
}

export function listFeedback(filter: FeedbackFilter) {
  return get<{ success: boolean; data: FeedbackPage }>(`/api/v1/feedback${feedbackQuery(filter)}`)
}

export function addFeedbackToEval(id: string, setId: string, answer?: string) {
  return post<{ success: boolean; data: MessageFeedback }>(`/api/v1/feedback/${enc(id)}/eval`,
    { set_id: setId, answer: answer || '' })
}

export function addFeedbackToFaq(id: string, baseId: string, answer?: string) {
  return post<{ success: boolean; data: MessageFeedback }>(`/api/v1/feedback/${enc(id)}/faq`,
    { knowledge_base_id: baseId, answer: answer || '' })
}

export function setFeedbackStatus(id: string, status: Extract<FeedbackStatus, 'new' | 'dismissed'>) {
  return post<{ success: boolean; data: MessageFeedback }>(`/api/v1/feedback/${enc(id)}/status`, { status })
}
