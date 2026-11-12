// Thumbs up and down on answers, and their review in Pilotage.

export const FEEDBACK_UP = 1
export const FEEDBACK_DOWN = -1
export const MAX_FEEDBACK_COMMENT = 2000
export const MAX_FEEDBACK_ANSWER = 4000

export type FeedbackRating = typeof FEEDBACK_UP | typeof FEEDBACK_DOWN
export type FeedbackStatus = 'new' | 'eval' | 'faq' | 'dismissed'

export interface FeedbackInput {
  rating: FeedbackRating
  comment?: string
  corrected_answer?: string
}

export interface MessageFeedback {
  id: string
  session_id?: string
  message_id: string
  user_id?: string
  agent_id?: string
  rating: FeedbackRating
  comment: string
  corrected_answer: string
  question?: string
  answer?: string
  sources?: string[]
  status?: FeedbackStatus
  eval_set_id?: string
  faq_base_id?: string
  created_at?: string
  updated_at?: string
}

export interface FeedbackSummary {
  up: number
  down: number
  to_review: number
}

export interface FeedbackPage {
  items: MessageFeedback[]
  total: number
  summary: FeedbackSummary
}

export interface FeedbackFilter {
  rating?: number
  status?: string
  agent_id?: string
  page?: number
  page_size?: number
}

/** The answer a promotion records: the correction, else a good answer. */
export function referenceAnswer(fb: Pick<MessageFeedback, 'rating' | 'corrected_answer' | 'answer'>): string {
  if (fb.corrected_answer?.trim()) return fb.corrected_answer.trim()
  if (fb.rating === FEEDBACK_UP) return (fb.answer || '').trim()
  return ''
}

/** Builds the query string of the review list, leaving out empty filters. */
export function feedbackQuery(f: FeedbackFilter): string {
  const q = new URLSearchParams()
  if (f.rating === FEEDBACK_UP || f.rating === FEEDBACK_DOWN) q.set('rating', String(f.rating))
  if (f.status) q.set('status', f.status)
  if (f.agent_id) q.set('agent_id', f.agent_id)
  if (f.page && f.page > 1) q.set('page', String(f.page))
  if (f.page_size) q.set('page_size', String(f.page_size))
  const qs = q.toString()
  return qs ? `?${qs}` : ''
}
