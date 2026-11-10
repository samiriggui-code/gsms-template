<template>
  <div class="eval-settings">
    <div class="section-header">
      <h2>{{ t('evalSuiteSettings.title') }}</h2>
      <p class="section-description">{{ t('evalSuiteSettings.description') }}</p>
    </div>

    <!-- List of the workspace test sets -->
    <template v-if="!editing">
      <div class="intro">
        <t-icon name="chart-bar" class="intro-icon" />
        <div>
          <p class="intro-title">{{ t('evalSuiteSettings.introTitle') }}</p>
          <p class="intro-desc">{{ t('evalSuiteSettings.introDescription') }}</p>
        </div>
      </div>
      <div class="toolbar">
        <t-button theme="primary" @click="openNew">
          <template #icon><t-icon name="add" /></template>
          {{ t('evalSuiteSettings.newSet') }}
        </t-button>
      </div>
      <t-table row-key="id" :data="sets" :columns="setColumns" :loading="loadingSets" size="small"
        :empty="t('evalSuiteSettings.empty')" table-layout="auto" hover @row-click="({ row }) => openSet(row.id)">
        <template #agent="{ row }">{{ agentName(row.agent_id) }}</template>
        <template #last_run="{ row }">
          <template v-if="row.last_run">
            <t-tag :theme="statusTheme(row.last_run.status)" variant="light" size="small">
              {{ t(`evalSuiteSettings.status.${row.last_run.status}`) }}
            </t-tag>
            <span class="muted"> {{ formatDate(row.last_run.created_at) }}</span>
          </template>
          <span v-else class="muted">{{ t('evalSuiteSettings.neverRun') }}</span>
        </template>
        <template #scores="{ row }">
          <span v-if="row.last_run" class="scores">{{ scoreLine(row.last_run) }}</span>
        </template>
        <template #actions="{ row }">
          <t-popconfirm :content="t('evalSuiteSettings.deleteConfirm')" @confirm="removeSet(row.id)">
            <t-button variant="text" theme="danger" size="small" @click.stop>
              {{ t('evalSuiteSettings.delete') }}
            </t-button>
          </t-popconfirm>
        </template>
      </t-table>
    </template>

    <!-- One test set: its questions, its runs -->
    <template v-else>
      <t-button variant="text" class="back" @click="closeSet">
        <template #icon><t-icon name="chevron-left" /></template>
        {{ t('evalSuiteSettings.back') }}
      </t-button>

      <div class="settings-group">
        <div class="setting-row">
          <div class="setting-info">
            <label>{{ t('evalSuiteSettings.nameLabel') }}</label>
          </div>
          <div class="setting-control">
            <t-input v-model="draft.name" :maxlength="120" :placeholder="t('evalSuiteSettings.namePlaceholder')" />
          </div>
        </div>
        <div class="setting-row">
          <div class="setting-info">
            <label>{{ t('evalSuiteSettings.agentLabel') }}</label>
            <p class="desc">{{ t('evalSuiteSettings.agentDescription') }}</p>
          </div>
          <div class="setting-control">
            <t-select v-model="draft.agent_id" :options="agentOptions" filterable
              :placeholder="t('evalSuiteSettings.agentPlaceholder')" />
          </div>
        </div>
      </div>

      <t-tabs v-model="tab" class="set-tabs">
        <t-tab-panel v-if="draft.id" value="runs" :label="t('evalSuiteSettings.runsTitle')" />
        <t-tab-panel value="questions"
          :label="t('evalSuiteSettings.questionsTitle', { count: draft.cases.length, max: MAX_EVAL_CASES })" />
      </t-tabs>

      <template v-if="tab === 'questions' || !draft.id">
        <p class="desc block-desc">{{ t('evalSuiteSettings.questionsDescription') }}</p>

        <div v-for="(item, index) in draft.cases" :key="index" class="case-card">
          <div class="case-head">
            <span class="case-number">{{ index + 1 }}</span>
            <t-button variant="text" theme="danger" size="small" @click="draft.cases.splice(index, 1)">
              <template #icon><t-icon name="delete" /></template>
            </t-button>
          </div>
          <t-textarea v-model="item.question" :autosize="{ minRows: 1, maxRows: 4 }" :maxlength="2000"
            :placeholder="t('evalSuiteSettings.questionPlaceholder')" />
          <t-textarea v-model="item.expected_answer" :autosize="{ minRows: 1, maxRows: 6 }" :maxlength="4000"
            :placeholder="t('evalSuiteSettings.expectedAnswerPlaceholder')" />
          <t-input v-model="item.sources_text" :placeholder="t('evalSuiteSettings.expectedSourcesPlaceholder')" />
        </div>

        <div class="case-actions">
          <t-button variant="outline" :disabled="draft.cases.length >= MAX_EVAL_CASES" @click="addCase">
            <template #icon><t-icon name="add" /></template>
            {{ t('evalSuiteSettings.addQuestion') }}
          </t-button>
          <t-button variant="outline" @click="csvInput?.click()">
            <template #icon><t-icon name="upload" /></template>
            {{ t('evalSuiteSettings.importCsv') }}
          </t-button>
          <input ref="csvInput" type="file" accept=".csv,text/csv,text/plain" class="hidden-input" @change="importCsv" />
          <span class="muted csv-hint">{{ t('evalSuiteSettings.csvHint') }}</span>
        </div>

      </template>

      <div v-if="tab === 'questions' || !draft.id || dirty" class="actions">
        <t-button theme="primary" :loading="saving" :disabled="!canSave" @click="saveSet">
          {{ t('evalSuiteSettings.save') }}
        </t-button>
      </div>

      <template v-if="draft.id && tab === 'runs'">
        <p class="desc block-desc">{{ t('evalSuiteSettings.runsDescription') }}</p>
        <div class="run-bar">
          <div class="judge-switch">
            <t-switch v-model="useJudge" />
            <span>{{ t('evalSuiteSettings.useJudge') }}</span>
            <t-tooltip :content="t('evalSuiteSettings.useJudgeHint')">
              <t-icon name="help-circle" class="muted" />
            </t-tooltip>
          </div>
          <t-button theme="primary" :loading="starting" :disabled="dirty || running || !draft.cases.length"
            @click="startRun">
            <template #icon><t-icon name="play-circle" /></template>
            {{ t('evalSuiteSettings.run') }}
          </t-button>
        </div>
        <p v-if="dirty" class="muted">{{ t('evalSuiteSettings.saveBeforeRun') }}</p>

        <t-table row-key="id" :data="runs" :columns="runColumns" :loading="loadingRuns" size="small"
          :empty="t('evalSuiteSettings.noRuns')" table-layout="auto" hover
          @row-click="({ row }) => openRun(row.id)">
          <template #created_at="{ row }">{{ formatDate(row.created_at) }}</template>
          <template #status="{ row }">
            <t-tag :theme="statusTheme(row.status)" variant="light" size="small">
              {{ t(`evalSuiteSettings.status.${row.status}`) }}
            </t-tag>
            <span v-if="row.status === 'running'" class="muted"> {{ row.finished }}/{{ row.total }}</span>
          </template>
          <template #answered="{ row }">{{ row.summary.answered }}/{{ row.total }}</template>
          <template #sources="{ row }">{{ percent(row.summary.source_hits, row.summary.source_checked) }}</template>
          <template #coverage="{ row }">
            {{ row.summary.coverage_checked ? percent(row.summary.avg_coverage, 1) : '–' }}
          </template>
          <template #judge="{ row }">
            {{ row.summary.judge_checked ? row.summary.avg_judge.toFixed(1) + ' / 5' : '–' }}
          </template>
          <template #duration="{ row }">{{ seconds(row.summary.avg_duration_ms) }}</template>
          <template #tokens="{ row }">{{ row.summary.total_tokens.toLocaleString(locale) }}</template>
        </t-table>

        <!-- Detail of a run, and its comparison with an earlier one -->
        <template v-if="currentRun">
          <h3 class="group-title">
            {{ t('evalSuiteSettings.runDetailTitle', { date: formatDate(currentRun.created_at) }) }}
          </h3>
          <t-alert v-if="currentRun.error" theme="error" :message="currentRun.error" class="block-alert" />
          <div class="compare-bar">
            <span>{{ t('evalSuiteSettings.compareWith') }}</span>
            <t-select v-model="compareId" :options="compareOptions" clearable class="compare-select"
              :placeholder="t('evalSuiteSettings.comparePlaceholder')" />
          </div>

          <t-table v-if="comparison" row-key="key" :data="comparison" :columns="compareColumns" size="small"
            table-layout="auto">
            <template #before="{ row }">{{ gradeLabel(row.before) }}</template>
            <template #after="{ row }">{{ gradeLabel(row.after) }}</template>
            <template #change="{ row }">
              <t-tag :theme="changeTheme(row.change)" variant="light" size="small">
                {{ t(`evalSuiteSettings.change.${row.change}`) }}
              </t-tag>
            </template>
          </t-table>

          <t-table v-else row-key="id" :data="currentRun.results || []" :columns="resultColumns" size="small"
            table-layout="auto" :expanded-row-keys="expanded" expand-on-row-click
            @expand-change="(keys: any) => (expanded = keys)">
            <template #position="{ row }">{{ row.position + 1 }}</template>
            <template #question="{ row }"><span class="clamp">{{ row.question }}</span></template>
            <template #source_hit="{ row }">
              <t-tag v-if="row.source_hit !== null" :theme="row.source_hit ? 'success' : 'danger'" variant="light"
                size="small">
                {{ row.source_hit ? t('evalSuiteSettings.found') : t('evalSuiteSettings.missing') }}
              </t-tag>
              <span v-else class="muted">–</span>
            </template>
            <template #coverage="{ row }">{{ row.coverage === null ? '–' : percent(row.coverage, 1) }}</template>
            <template #judge="{ row }">
              <t-tooltip v-if="row.judge_score !== null" :content="row.judge_reason || '–'">
                <span>{{ row.judge_score }} / 5</span>
              </t-tooltip>
              <span v-else class="muted">–</span>
            </template>
            <template #duration="{ row }">{{ seconds(row.duration_ms) }}</template>
            <template #error="{ row }">
              <t-tag v-if="row.error" theme="danger" variant="light" size="small">
                {{ t('evalSuiteSettings.failed') }}
              </t-tag>
            </template>
            <template #expandedRow="{ row }">
              <div class="expanded">
                <p v-if="row.error" class="error-text">{{ row.error }}</p>
                <p class="label">{{ t('evalSuiteSettings.answer') }}</p>
                <p class="answer">{{ row.answer || '–' }}</p>
                <p class="label">{{ t('evalSuiteSettings.sourcesFound') }}</p>
                <p class="answer">{{ row.sources.length ? row.sources.join(' · ') : '–' }}</p>
                <template v-if="row.judge_reason">
                  <p class="label">{{ t('evalSuiteSettings.judgeReason') }}</p>
                  <p class="answer">{{ row.judge_reason }}</p>
                </template>
              </div>
            </template>
          </t-table>
        </template>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { listAgents } from '@/api/agent'
import {
  MAX_EVAL_CASES,
  compareRuns,
  createEvalSet,
  deleteEvalSet,
  emptyEvalCase,
  getEvalRun,
  getEvalSet,
  listEvalRuns,
  listEvalSets,
  parseEvalCsv,
  parseSources,
  percent,
  resultGrade,
  startEvalRun,
  updateEvalSet,
  type EvalCase,
  type EvalComparisonRow,
  type EvalResult,
  type EvalRun,
  type EvalSet,
} from '@/api/evalSuite'

const POLL_MS = 3000

const { t, locale } = useI18n()
const authStore = useAuthStore()

// Agents, for the picker and the labels.
const agents = ref<{ id: string; name: string }[]>([])
const agentOptions = computed(() => agents.value.map((a) => ({ label: a.name, value: a.id })))
const agentName = (id: string) => agents.value.find((a) => a.id === id)?.name || id

const loadAgents = async () => {
  try {
    const res = await listAgents()
    agents.value = (res?.data || []).map((a: any) => ({ id: a.id, name: a.name }))
  } catch {
    agents.value = []
  }
}

// List of sets.
const sets = ref<EvalSet[]>([])
const loadingSets = ref(false)

const loadSets = async () => {
  loadingSets.value = true
  try {
    const res = await listEvalSets()
    sets.value = res?.data || []
  } catch (error: any) {
    MessagePlugin.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
  } finally {
    loadingSets.value = false
  }
}

const setColumns = computed(() => [
  { colKey: 'name', title: t('evalSuiteSettings.columns.name') },
  { colKey: 'agent', title: t('evalSuiteSettings.columns.agent') },
  { colKey: 'case_count', title: t('evalSuiteSettings.columns.questions') },
  { colKey: 'last_run', title: t('evalSuiteSettings.columns.lastRun') },
  { colKey: 'scores', title: t('evalSuiteSettings.columns.scores') },
  { colKey: 'actions', title: '', align: 'right' as const },
])

const removeSet = async (id: string) => {
  try {
    await deleteEvalSet(id)
    MessagePlugin.success(t('evalSuiteSettings.deleted'))
    await loadSets()
  } catch (error: any) {
    MessagePlugin.error(t('evalSuiteSettings.saveFailed', { message: error?.message || '' }))
  }
}

// Editor of one set.
interface Draft { id: string; name: string; agent_id: string; cases: DraftCase[] }
const editing = ref(false)
const draft = reactive<Draft>({ id: '', name: '', agent_id: '', cases: [] })
const savedJson = ref('')
const saving = ref(false)
const csvInput = ref<HTMLInputElement | null>(null)
const tab = ref<'runs' | 'questions'>('questions')

// The sources field keeps what is typed; it is split on save.
type DraftCase = EvalCase & { sources_text: string }
const toDraftCase = (c: EvalCase): DraftCase => ({
  question: c.question,
  expected_answer: c.expected_answer || '',
  expected_sources: [...(c.expected_sources || [])],
  sources_text: (c.expected_sources || []).join(' | '),
})

const payload = () => ({
  name: draft.name.trim(),
  agent_id: draft.agent_id,
  cases: draft.cases
    .map((c) => ({
      question: c.question.trim(),
      expected_answer: c.expected_answer.trim(),
      expected_sources: parseSources(c.sources_text),
    }))
    .filter((c) => c.question),
})
const dirty = computed(() => JSON.stringify(payload()) !== savedJson.value)
const canSave = computed(() => !!draft.name.trim() && !!draft.agent_id && dirty.value)

const fillDraft = (set: EvalSet | null) => {
  draft.id = set?.id || ''
  draft.name = set?.name || ''
  draft.agent_id = set?.agent_id || agents.value[0]?.id || ''
  draft.cases = (set?.cases || []).map(toDraftCase)
  if (!draft.cases.length) draft.cases.push(toDraftCase(emptyEvalCase()))
  savedJson.value = set ? JSON.stringify(payload()) : ''
}

const openNew = () => {
  fillDraft(null)
  tab.value = 'questions'
  runs.value = []
  currentRun.value = null
  editing.value = true
}

const openSet = async (id: string) => {
  try {
    const res = await getEvalSet(id)
    fillDraft(res.data)
    tab.value = 'runs'
    editing.value = true
    currentRun.value = null
    await loadRuns()
  } catch (error: any) {
    MessagePlugin.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
  }
}

const closeSet = () => {
  editing.value = false
  stopPolling()
  void loadSets()
}

const addCase = () => {
  if (draft.cases.length < MAX_EVAL_CASES) draft.cases.push(toDraftCase(emptyEvalCase()))
}

const importCsv = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  const rows = parseEvalCsv(await file.text())
  if (!rows.length) {
    MessagePlugin.warning(t('evalSuiteSettings.csvEmpty'))
    return
  }
  const kept = draft.cases.filter((c) => c.question.trim())
  const room = MAX_EVAL_CASES - kept.length
  draft.cases = [...kept, ...rows.slice(0, room).map(toDraftCase)]
  MessagePlugin.success(t('evalSuiteSettings.csvImported', { count: Math.min(rows.length, room) }))
}

const saveSet = async () => {
  saving.value = true
  try {
    const body = payload()
    const res = draft.id ? await updateEvalSet(draft.id, body) : await createEvalSet(body)
    fillDraft(res.data)
    MessagePlugin.success(t('evalSuiteSettings.saved'))
    await loadRuns()
  } catch (error: any) {
    MessagePlugin.error(t('evalSuiteSettings.saveFailed', { message: error?.message || '' }))
  } finally {
    saving.value = false
  }
}

// Runs.
const runs = ref<EvalRun[]>([])
const loadingRuns = ref(false)
const useJudge = ref(false)
const starting = ref(false)
const currentRun = ref<EvalRun | null>(null)
const expanded = ref<string[]>([])
const running = computed(() => runs.value.some((r) => r.status === 'running'))
let pollTimer: ReturnType<typeof setTimeout> | null = null

const runColumns = computed(() => [
  { colKey: 'created_at', title: t('evalSuiteSettings.columns.date') },
  { colKey: 'agent_name', title: t('evalSuiteSettings.columns.agent') },
  { colKey: 'status', title: t('evalSuiteSettings.columns.status') },
  { colKey: 'answered', title: t('evalSuiteSettings.columns.answered') },
  { colKey: 'sources', title: t('evalSuiteSettings.columns.sources') },
  { colKey: 'coverage', title: t('evalSuiteSettings.columns.coverage') },
  { colKey: 'judge', title: t('evalSuiteSettings.columns.judge') },
  { colKey: 'duration', title: t('evalSuiteSettings.columns.duration') },
  { colKey: 'tokens', title: t('evalSuiteSettings.columns.tokens') },
])

const resultColumns = computed(() => [
  { colKey: 'position', title: '#' },
  { colKey: 'question', title: t('evalSuiteSettings.columns.question') },
  { colKey: 'source_hit', title: t('evalSuiteSettings.columns.sources') },
  { colKey: 'coverage', title: t('evalSuiteSettings.columns.coverage') },
  { colKey: 'judge', title: t('evalSuiteSettings.columns.judge') },
  { colKey: 'duration', title: t('evalSuiteSettings.columns.time') },
  { colKey: 'error', title: '' },
])

const compareColumns = computed(() => [
  { colKey: 'question', title: t('evalSuiteSettings.columns.question') },
  { colKey: 'before', title: t('evalSuiteSettings.columns.before') },
  { colKey: 'after', title: t('evalSuiteSettings.columns.after') },
  { colKey: 'change', title: t('evalSuiteSettings.columns.change') },
])

const stopPolling = () => {
  if (pollTimer) clearTimeout(pollTimer)
  pollTimer = null
}

const schedulePoll = () => {
  stopPolling()
  if (running.value) pollTimer = setTimeout(() => void loadRuns(true), POLL_MS)
}

const loadRuns = async (quiet = false) => {
  if (!draft.id) return
  if (!quiet) loadingRuns.value = true
  try {
    const res = await listEvalRuns(draft.id)
    runs.value = res?.data || []
    const open = currentRun.value
    if (open && open.status === 'running') {
      const fresh = runs.value.find((r) => r.id === open.id)
      if (fresh && fresh.status !== 'running') await openRun(open.id)
    }
  } catch (error: any) {
    if (!quiet) MessagePlugin.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
  } finally {
    loadingRuns.value = false
    schedulePoll()
  }
}

const startRun = async () => {
  starting.value = true
  try {
    const res = await startEvalRun(draft.id, useJudge.value)
    MessagePlugin.success(t('evalSuiteSettings.runStarted'))
    currentRun.value = res.data
    await loadRuns(true)
  } catch (error: any) {
    MessagePlugin.error(t('evalSuiteSettings.runFailed', { message: error?.message || '' }))
  } finally {
    starting.value = false
  }
}

// Detail and comparison.
const compareId = ref<string>('')
const compareRun = ref<EvalRun | null>(null)

const openRun = async (id: string) => {
  try {
    const res = await getEvalRun(id)
    currentRun.value = res.data
    expanded.value = []
    compareId.value = ''
  } catch (error: any) {
    MessagePlugin.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
  }
}

const compareOptions = computed(() =>
  runs.value
    .filter((r) => r.id !== currentRun.value?.id && r.status !== 'running')
    .map((r) => ({ label: `${formatDate(r.created_at)} · ${r.agent_name}`, value: r.id })),
)

watch(compareId, async (id) => {
  compareRun.value = null
  if (!id) return
  try {
    const res = await getEvalRun(id)
    compareRun.value = res.data
  } catch (error: any) {
    MessagePlugin.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
  }
})

const comparison = computed<EvalComparisonRow[] | null>(() => {
  if (!compareRun.value || !currentRun.value) return null
  const [older, newer] = new Date(compareRun.value.created_at) <= new Date(currentRun.value.created_at)
    ? [compareRun.value, currentRun.value]
    : [currentRun.value, compareRun.value]
  return compareRuns(older, newer)
})

// Formatting.
const formatDate = (value: string) => {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString(locale.value)
}
const seconds = (ms: number) =>
  ms ? `${(ms / 1000).toLocaleString(locale.value, { maximumFractionDigits: 1, minimumFractionDigits: 1 })} s` : '–'
const statusTheme = (status: string) =>
  status === 'succeeded' ? 'success' : status === 'failed' ? 'danger' : 'primary'
const changeTheme = (change: string) =>
  change === 'better' ? 'success' : change === 'worse' ? 'danger' : 'default'
const gradeLabel = (r?: EvalResult) => {
  const grade = resultGrade(r)
  return grade === null ? '–' : percent(grade, 1)
}
const scoreLine = (run: EvalRun) => {
  const s = run.summary
  const parts = [`${t('evalSuiteSettings.columns.sources')} ${percent(s.source_hits, s.source_checked)}`]
  if (s.coverage_checked) parts.push(`${t('evalSuiteSettings.columns.coverage')} ${percent(s.avg_coverage, 1)}`)
  if (s.judge_checked) parts.push(`${t('evalSuiteSettings.columns.judge')} ${s.avg_judge.toFixed(1)}/5`)
  return parts.join(' · ')
}

const reload = () => {
  editing.value = false
  stopPolling()
  void loadAgents()
  void loadSets()
}

watch(() => authStore.effectiveTenantId, reload)
onMounted(reload)
onBeforeUnmount(stopPolling)
</script>

<style lang="less" scoped>
@import (reference) '@/components/css/settings-section.less';

.eval-settings {
  width: 100%;
}

.section-header {
  .settings-section-header();
}

.intro {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 14px 16px;
  margin-bottom: 16px;
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
}

.intro-icon {
  color: var(--td-brand-color);
  margin-top: 2px;
  flex-shrink: 0;
}

.intro-title {
  margin: 0 0 4px 0;
  font-size: var(--app-text-base);
  font-weight: 500;
  color: var(--td-text-color-primary);
}

.intro-desc {
  margin: 0;
  font-size: var(--app-text-md);
  line-height: 1.6;
  color: var(--td-text-color-secondary);
}

.toolbar,
.actions {
  display: flex;
  justify-content: flex-end;
  margin: 12px 0;
}

.back {
  margin-bottom: 8px;
}

.set-tabs {
  margin: 20px 0 12px;
}

.settings-group {
  display: flex;
  flex-direction: column;
}

.setting-row {
  .setting-row();
}

.setting-info {
  .setting-info();
}

.setting-control {
  .setting-control();
  min-width: 260px;
}

.group-title {
  margin: 28px 0 4px;
  font-size: var(--app-text-base);
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.block-desc {
  margin: 0 0 12px;
  font-size: var(--app-text-md);
  color: var(--td-text-color-secondary);
}

.case-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  margin-bottom: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
}

.case-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.case-number {
  font-size: var(--app-text-sm);
  font-weight: 600;
  color: var(--td-text-color-secondary);
}

.case-actions,
.run-bar,
.compare-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin: 8px 0 12px;
}

.run-bar {
  justify-content: space-between;
}

.judge-switch {
  display: flex;
  align-items: center;
  gap: 8px;
}

.compare-select {
  width: 320px;
  max-width: 100%;
}

.hidden-input {
  display: none;
}

.muted,
.csv-hint {
  color: var(--td-text-color-placeholder);
  font-size: var(--app-text-sm);
}

.scores {
  color: var(--td-text-color-secondary);
}

.block-alert {
  margin-bottom: 12px;
}

.clamp {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.expanded {
  padding: 4px 8px;

  .label {
    margin: 8px 0 2px;
    font-size: var(--app-text-sm);
    font-weight: 600;
    color: var(--td-text-color-secondary);
  }

  .answer {
    margin: 0;
    white-space: pre-wrap;
    word-break: break-word;
  }

  .error-text {
    margin: 0;
    color: var(--td-error-color);
  }
}
</style>
