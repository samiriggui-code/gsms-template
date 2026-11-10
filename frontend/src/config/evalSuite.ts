// Types and pure helpers of the workspace test sets (Settings → Evaluations).
// Kept free of the HTTP client so they can be unit tested.

export const MAX_EVAL_CASES = 100
export const MAX_EVAL_EXPECTED_SOURCES = 10

export type EvalRunStatus = 'running' | 'succeeded' | 'failed'

export interface EvalCase {
  id?: string
  position?: number
  question: string
  expected_answer: string
  expected_sources: string[]
}

export interface EvalSummary {
  answered: number
  failed: number
  source_checked: number
  source_hits: number
  coverage_checked: number
  avg_coverage: number
  judge_checked: number
  avg_judge: number
  avg_duration_ms: number
  total_tokens: number
}

export interface EvalResult {
  id: string
  case_id: string
  position: number
  question: string
  answer: string
  sources: string[]
  source_hit: boolean | null
  coverage: number | null
  judge_score: number | null
  judge_reason: string
  duration_ms: number
  tokens: number
  error: string
}

export interface EvalRun {
  id: string
  set_id: string
  agent_id: string
  agent_name: string
  status: EvalRunStatus
  use_judge: boolean
  total: number
  finished: number
  summary: EvalSummary
  error: string
  created_at: string
  finished_at: string | null
  results?: EvalResult[]
}

export interface EvalSet {
  id: string
  name: string
  agent_id: string
  created_at: string
  updated_at: string
  cases?: EvalCase[]
  case_count: number
  last_run?: EvalRun
}

export interface EvalSetInput {
  name: string
  agent_id: string
  cases: EvalCase[]
}

export const emptyEvalCase = (): EvalCase => ({ question: '', expected_answer: '', expected_sources: [] })

/** Splits the "expected sources" field: one per line, or separated by | or ;. */
export function parseSources(text: string): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const raw of text.split(/[\n|;]/)) {
    const source = raw.trim()
    const key = source.toLowerCase()
    if (!source || seen.has(key)) continue
    seen.add(key)
    out.push(source)
  }
  return out.slice(0, MAX_EVAL_EXPECTED_SOURCES)
}

/** Splits one CSV line, with quotes, on the given separator. */
function splitCsvLine(line: string, sep: string): string[] {
  const cells: string[] = []
  let cell = ''
  let quoted = false
  for (let i = 0; i < line.length; i++) {
    const ch = line[i]
    if (quoted) {
      if (ch === '"' && line[i + 1] === '"') {
        cell += '"'
        i++
      } else if (ch === '"') {
        quoted = false
      } else {
        cell += ch
      }
    } else if (ch === '"') {
      quoted = true
    } else if (ch === sep) {
      cells.push(cell)
      cell = ''
    } else {
      cell += ch
    }
  }
  cells.push(cell)
  return cells.map((c) => c.trim())
}

/** Splits CSV text into lines, keeping line breaks inside quotes. */
function splitCsvRows(text: string): string[] {
  const rows: string[] = []
  let row = ''
  let quoted = false
  for (const ch of text.replace(/\r\n?/g, '\n')) {
    if (ch === '"') quoted = !quoted
    if (ch === '\n' && !quoted) {
      rows.push(row)
      row = ''
      continue
    }
    row += ch
  }
  rows.push(row)
  return rows.filter((r) => r.trim() !== '')
}

const HEADER_WORDS = ['question', 'questions']

/**
 * Reads questions from CSV text: question, expected answer, expected sources
 * (separated by |). The separator is ; or , (the one of the first line), and
 * a first line whose first cell is "question" is a header.
 */
export function parseEvalCsv(text: string): EvalCase[] {
  const rows = splitCsvRows(text.replace(/^﻿/, ''))
  if (rows.length === 0) return []
  const first = rows[0]
  const sep = (first.match(/;/g) || []).length >= (first.match(/,/g) || []).length ? ';' : ','
  const out: EvalCase[] = []
  rows.forEach((row, index) => {
    const [question = '', expected = '', sources = ''] = splitCsvLine(row, sep)
    if (index === 0 && HEADER_WORDS.includes(question.toLowerCase())) return
    if (!question) return
    out.push({ question, expected_answer: expected, expected_sources: parseSources(sources) })
  })
  return out.slice(0, MAX_EVAL_CASES)
}

/** Share as a whole percent, or a dash when nothing was checked. */
export function percent(part: number, total: number): string {
  if (!total) return '–'
  return `${Math.round((part / total) * 100)} %`
}

export function sourceRate(summary: EvalSummary): number | null {
  return summary.source_checked ? summary.source_hits / summary.source_checked : null
}

/** One line per question of the newer run, with the older run's result beside it. */
export interface EvalComparisonRow {
  key: string
  question: string
  before?: EvalResult
  after?: EvalResult
  change: 'better' | 'worse' | 'same' | 'new'
}

/** A 0 to 1 grade of a result: judge score first, then coverage, then the source check. */
export function resultGrade(r?: EvalResult): number | null {
  if (!r) return null
  if (r.error) return 0
  if (r.judge_score != null) return (r.judge_score - 1) / 4
  if (r.coverage != null) return r.coverage
  if (r.source_hit != null) return r.source_hit ? 1 : 0
  return null
}

export function compareRuns(before: EvalRun, after: EvalRun): EvalComparisonRow[] {
  const keyOf = (r: EvalResult) => r.case_id || r.question.trim().toLowerCase()
  const older = new Map((before.results || []).map((r) => [keyOf(r), r]))
  return (after.results || []).map((r) => {
    const key = keyOf(r)
    const prev = older.get(key) || (before.results || []).find((p) => p.question.trim() === r.question.trim())
    const a = resultGrade(prev)
    const b = resultGrade(r)
    let change: EvalComparisonRow['change'] = 'same'
    if (!prev || a == null || b == null) change = prev ? 'same' : 'new'
    else if (b - a > 0.05) change = 'better'
    else if (a - b > 0.05) change = 'worse'
    return { key, question: r.question, before: prev, after: r, change }
  })
}
