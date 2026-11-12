import assert from 'node:assert/strict'
import test from 'node:test'
import { FEEDBACK_DOWN, FEEDBACK_UP, feedbackQuery, referenceAnswer } from './messageFeedback'

test('the reference answer is the correction, else a good answer', () => {
  assert.equal(referenceAnswer({ rating: FEEDBACK_DOWN, corrected_answer: ' 14 jours ', answer: 'faux' }), '14 jours')
  assert.equal(referenceAnswer({ rating: FEEDBACK_UP, corrected_answer: '', answer: ' juste ' }), 'juste')
  assert.equal(referenceAnswer({ rating: FEEDBACK_DOWN, corrected_answer: '', answer: 'faux' }), '')
})

test('the review query leaves out empty filters', () => {
  assert.equal(feedbackQuery({}), '')
  assert.equal(feedbackQuery({ rating: 0, status: '', agent_id: '', page: 1 }), '')
  assert.equal(feedbackQuery({ rating: FEEDBACK_DOWN, status: 'new', agent_id: 'a 1', page: 2, page_size: 20 }),
    '?rating=-1&status=new&agent_id=a+1&page=2&page_size=20')
})
