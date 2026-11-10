import { describe, it } from 'node:test'
import assert from 'node:assert/strict'
import { compareRuns, parseEvalCsv, parseSources, percent, resultGrade, type EvalResult, type EvalRun } from './evalSuite'

const result = (over: Partial<EvalResult>): EvalResult => ({
  id: 'r', case_id: '', position: 0, question: 'Q', answer: '', sources: [], source_hit: null,
  coverage: null, judge_score: null, judge_reason: '', duration_ms: 0, tokens: 0, error: '', ...over,
})

const run = (results: EvalResult[]): EvalRun => ({
  id: 'run', set_id: 's', agent_id: 'a', agent_name: 'A', status: 'succeeded', use_judge: false, total: 0,
  finished: 0, error: '', created_at: '', finished_at: null, results,
  summary: {
    answered: 0, failed: 0, source_checked: 0, source_hits: 0, coverage_checked: 0, avg_coverage: 0,
    judge_checked: 0, avg_judge: 0, avg_duration_ms: 0, total_tokens: 0,
  },
})

describe('evalSuite helpers', () => {
  it('splits the expected sources and drops duplicates', () => {
    assert.deepEqual(parseSources(' CGV | tarifs.pdf\ncgv ;  '), ['CGV', 'tarifs.pdf'])
  })

  it('reads a CSV with a header, quotes and the ; separator', () => {
    const csv = '﻿Question;Réponse attendue;Sources\n' +
      '"Quel délai ; de rétractation ?";"14 jours, ""calendaires""";CGV|Conditions\n' +
      ';sans question;\n' +
      'Les tarifs ?;;\n'
    assert.deepEqual(parseEvalCsv(csv), [
      { question: 'Quel délai ; de rétractation ?', expected_answer: '14 jours, "calendaires"',
        expected_sources: ['CGV', 'Conditions'] },
      { question: 'Les tarifs ?', expected_answer: '', expected_sources: [] },
    ])
  })

  it('reads a CSV with commas and no header', () => {
    assert.equal(parseEvalCsv('Q1,R1\r\nQ2,R2,doc').length, 2)
  })

  it('formats a share as a percent', () => {
    assert.equal(percent(1, 3), '33 %')
    assert.equal(percent(0, 0), '–')
  })

  it('grades a result from the judge, then coverage, then sources', () => {
    assert.equal(resultGrade(result({ judge_score: 5, coverage: 0 })), 1)
    assert.equal(resultGrade(result({ coverage: 0.5 })), 0.5)
    assert.equal(resultGrade(result({ source_hit: false })), 0)
    assert.equal(resultGrade(result({ error: 'boom', coverage: 1 })), 0)
    assert.equal(resultGrade(result({})), null)
  })

  it('compares two runs question by question', () => {
    const before = run([result({ case_id: 'c1', coverage: 0.2 }), result({ case_id: 'c2', coverage: 0.9 })])
    const after = run([
      result({ case_id: 'c1', coverage: 0.8 }),
      result({ case_id: 'c2', coverage: 0.4 }),
      result({ case_id: 'c3', question: 'Nouvelle', coverage: 1 }),
    ])
    assert.deepEqual(compareRuns(before, after).map((r) => r.change), ['better', 'worse', 'new'])
  })
})
