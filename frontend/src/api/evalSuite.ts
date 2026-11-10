import { del, get, post, put } from '@/utils/request'
import type { EvalRun, EvalSet, EvalSetInput } from '@/config/evalSuite'

export * from '@/config/evalSuite'

const BASE = '/api/v1/eval-suites'

export function listEvalSets() {
  return get<{ success: boolean; data: EvalSet[] }>(BASE)
}

export function getEvalSet(id: string) {
  return get<{ success: boolean; data: EvalSet }>(`${BASE}/${id}`)
}

export function createEvalSet(input: EvalSetInput) {
  return post<{ success: boolean; data: EvalSet }>(BASE, input)
}

export function updateEvalSet(id: string, input: EvalSetInput) {
  return put<{ success: boolean; data: EvalSet }>(`${BASE}/${id}`, input)
}

export function deleteEvalSet(id: string) {
  return del<{ success: boolean }>(`${BASE}/${id}`)
}

export function startEvalRun(setId: string, useJudge: boolean) {
  return post<{ success: boolean; data: EvalRun }>(`${BASE}/${setId}/runs`, { use_judge: useJudge })
}

export function listEvalRuns(setId: string) {
  return get<{ success: boolean; data: EvalRun[] }>(`${BASE}/${setId}/runs`)
}

export function getEvalRun(runId: string) {
  return get<{ success: boolean; data: EvalRun }>(`${BASE}/runs/${runId}`)
}
