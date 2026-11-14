<template>
  <div class="gs-ui w-full">
    <!-- List of the workspace test sets -->
    <template v-if="!editing">
      <div class="mb-4 flex items-start gap-2.5 rounded-lg bg-muted px-4 py-3.5">
        <ChartColumnIcon class="mt-0.5 size-4 shrink-0 text-primary" />
        <div>
          <p class="mb-1 text-base font-medium text-foreground">{{ t('evalSuiteSettings.introTitle') }}</p>
          <p class="text-sm leading-relaxed text-muted-foreground">{{ t('evalSuiteSettings.introDescription') }}</p>
        </div>
      </div>

      <div v-if="loadingSets && !sets.length" class="grid gap-2">
        <Skeleton v-for="n in 3" :key="n" class="h-10 rounded-md" />
      </div>

      <!-- Espace neuf : aucun jeu de test -->
      <Empty v-else-if="!sets.length" class="border border-dashed">
        <EmptyHeader>
          <EmptyMedia variant="icon"><ClipboardCheckIcon /></EmptyMedia>
          <EmptyTitle>{{ t('pilotage.empty.evalsTitle') }}</EmptyTitle>
          <EmptyDescription>{{ t('pilotage.empty.evalsDescription') }}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <Button @click="openNew"><PlusIcon />{{ t('evalSuiteSettings.newSet') }}</Button>
        </EmptyContent>
      </Empty>

      <template v-else>
        <div class="my-3 flex justify-end">
          <Button @click="openNew"><PlusIcon />{{ t('evalSuiteSettings.newSet') }}</Button>
        </div>
        <div class="overflow-x-auto rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{{ t('evalSuiteSettings.columns.name') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.agent') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.questions') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.lastRun') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.scores') }}</TableHead>
                <TableHead />
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="row in filteredSets" :key="row.id" class="cursor-pointer" @click="openSet(row.id)">
                <TableCell class="font-medium">{{ row.name }}</TableCell>
                <TableCell>{{ agentName(row.agent_id) }}</TableCell>
                <TableCell>{{ row.case_count }}</TableCell>
                <TableCell>
                  <template v-if="row.last_run">
                    <Badge :variant="tagVariant(statusTheme(row.last_run.status))">
                      {{ t(`evalSuiteSettings.status.${row.last_run.status}`) }}
                    </Badge>
                    <span class="text-muted-foreground"> {{ formatDate(row.last_run.created_at) }}</span>
                  </template>
                  <span v-else class="text-muted-foreground">{{ t('evalSuiteSettings.neverRun') }}</span>
                </TableCell>
                <TableCell class="text-muted-foreground">{{ row.last_run ? scoreLine(row.last_run) : '' }}</TableCell>
                <TableCell class="text-right">
                  <Button variant="ghost" size="sm" class="text-destructive hover:text-destructive"
                    @click.stop="askRemove(row)">
                    {{ t('evalSuiteSettings.delete') }}
                  </Button>
                </TableCell>
              </TableRow>
              <TableEmpty v-if="!filteredSets.length" :colspan="6">
                <div class="flex flex-col items-center gap-2">
                  <span>{{ t('pilotage.noMatch') }}</span>
                  <Button variant="outline" size="sm" @click="emit('clearQuery')">{{ t('pilotage.clear') }}</Button>
                </div>
              </TableEmpty>
            </TableBody>
          </Table>
        </div>
      </template>
    </template>

    <!-- One test set: its questions, its runs -->
    <template v-else>
      <Button variant="ghost" class="mb-2 -ml-2" @click="closeSet">
        <ChevronLeftIcon />{{ t('evalSuiteSettings.back') }}
      </Button>

      <div class="flex flex-col">
        <div class="flex flex-col gap-3 border-b py-5 md:flex-row md:items-start md:justify-between md:gap-6">
          <Label for="eval-set-name" class="text-base font-medium">{{ t('evalSuiteSettings.nameLabel') }}</Label>
          <Input id="eval-set-name" v-model="draft.name" :maxlength="120" class="md:w-[320px]"
            :placeholder="t('evalSuiteSettings.namePlaceholder')" />
        </div>
        <div class="flex flex-col gap-3 py-5 md:flex-row md:items-start md:justify-between md:gap-6">
          <div class="min-w-0 md:max-w-[65%]">
            <Label class="mb-1 text-base font-medium">{{ t('evalSuiteSettings.agentLabel') }}</Label>
            <p class="text-sm text-muted-foreground">{{ t('evalSuiteSettings.agentDescription') }}</p>
          </div>
          <GsSearchSelect v-model="draft.agent_id" :options="agentOptions" class="md:w-[320px]"
            :placeholder="t('evalSuiteSettings.agentPlaceholder')" :aria-label="t('evalSuiteSettings.agentLabel')" />
        </div>
      </div>

      <Tabs v-model="tab" class="mt-5 mb-3">
        <TabsList class="h-auto flex-wrap">
          <TabsTrigger v-if="draft.id" value="runs">{{ t('evalSuiteSettings.runsTitle') }}</TabsTrigger>
          <TabsTrigger value="questions">
            {{ t('evalSuiteSettings.questionsTitle', { count: draft.cases.length, max: MAX_EVAL_CASES }) }}
          </TabsTrigger>
        </TabsList>
      </Tabs>

      <template v-if="tab === 'questions' || !draft.id">
        <p class="mb-3 text-sm text-muted-foreground">{{ t('evalSuiteSettings.questionsDescription') }}</p>

        <Card v-for="(item, index) in draft.cases" :key="index" class="mb-2.5 gap-2 p-3">
          <div class="flex items-center justify-between">
            <span class="text-sm font-semibold text-muted-foreground">{{ index + 1 }}</span>
            <Button variant="ghost" size="icon-sm" class="text-destructive hover:text-destructive"
              :aria-label="t('evalSuiteSettings.delete')" @click="draft.cases.splice(index, 1)">
              <Trash2Icon />
            </Button>
          </div>
          <Textarea v-model="item.question" :maxlength="2000" rows="1" class="min-h-9 max-h-28"
            :placeholder="t('evalSuiteSettings.questionPlaceholder')" />
          <Textarea v-model="item.expected_answer" :maxlength="4000" rows="1" class="min-h-9 max-h-40"
            :placeholder="t('evalSuiteSettings.expectedAnswerPlaceholder')" />
          <Input v-model="item.sources_text" :placeholder="t('evalSuiteSettings.expectedSourcesPlaceholder')" />
        </Card>

        <div class="mt-2 mb-3 flex flex-wrap items-center gap-3">
          <Button variant="outline" :disabled="draft.cases.length >= MAX_EVAL_CASES" @click="addCase">
            <PlusIcon />{{ t('evalSuiteSettings.addQuestion') }}
          </Button>
          <Button variant="outline" @click="csvInput?.click()">
            <UploadIcon />{{ t('evalSuiteSettings.importCsv') }}
          </Button>
          <input ref="csvInput" type="file" accept=".csv,text/csv,text/plain" class="hidden" @change="importCsv" />
          <span class="text-sm text-muted-foreground">{{ t('evalSuiteSettings.csvHint') }}</span>
        </div>
      </template>

      <div v-if="tab === 'questions' || !draft.id || dirty" class="my-3 flex justify-end">
        <Button :disabled="!canSave || saving" @click="saveSet">
          <Spinner v-if="saving" />
          {{ t('evalSuiteSettings.save') }}
        </Button>
      </div>

      <template v-if="draft.id && tab === 'runs'">
        <p class="mb-3 text-sm text-muted-foreground">{{ t('evalSuiteSettings.runsDescription') }}</p>
        <div class="mt-2 mb-3 flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-2">
            <Switch id="eval-judge" v-model="useJudge" />
            <Label for="eval-judge" class="font-normal">{{ t('evalSuiteSettings.useJudge') }}</Label>
            <GsTooltip :content="t('evalSuiteSettings.useJudgeHint')">
              <CircleHelpIcon class="size-4 text-muted-foreground" />
            </GsTooltip>
          </div>
          <Button :disabled="starting || dirty || running || !draft.cases.length" @click="startRun">
            <Spinner v-if="starting" />
            <CirclePlayIcon v-else />
            {{ t('evalSuiteSettings.run') }}
          </Button>
        </div>
        <p v-if="dirty" class="text-sm text-muted-foreground">{{ t('evalSuiteSettings.saveBeforeRun') }}</p>

        <div class="overflow-x-auto rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{{ t('evalSuiteSettings.columns.date') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.agent') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.status') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.answered') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.sources') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.coverage') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.judge') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.duration') }}</TableHead>
                <TableHead>{{ t('evalSuiteSettings.columns.tokens') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="loadingRuns && !runs.length">
                <TableCell :colspan="9"><Skeleton class="h-6" /></TableCell>
              </TableRow>
              <TableRow v-for="row in runs" :key="row.id" class="cursor-pointer"
                :data-state="currentRun?.id === row.id ? 'selected' : undefined" @click="openRun(row.id)">
                <TableCell>{{ formatDate(row.created_at) }}</TableCell>
                <TableCell>{{ row.agent_name }}</TableCell>
                <TableCell>
                  <Badge :variant="tagVariant(statusTheme(row.status))">
                    {{ t(`evalSuiteSettings.status.${row.status}`) }}
                  </Badge>
                  <span v-if="row.status === 'running'" class="text-muted-foreground"> {{ row.finished }}/{{ row.total }}</span>
                </TableCell>
                <TableCell>{{ row.summary.answered }}/{{ row.total }}</TableCell>
                <TableCell>{{ percent(row.summary.source_hits, row.summary.source_checked) }}</TableCell>
                <TableCell>{{ row.summary.coverage_checked ? percent(row.summary.avg_coverage, 1) : '–' }}</TableCell>
                <TableCell>{{ row.summary.judge_checked ? row.summary.avg_judge.toFixed(1) + ' / 5' : '–' }}</TableCell>
                <TableCell>{{ seconds(row.summary.avg_duration_ms) }}</TableCell>
                <TableCell class="tabular-nums">{{ row.summary.total_tokens.toLocaleString(locale) }}</TableCell>
              </TableRow>
              <TableEmpty v-if="!loadingRuns && !runs.length" :colspan="9">{{ t('evalSuiteSettings.noRuns') }}</TableEmpty>
            </TableBody>
          </Table>
        </div>

        <!-- Detail of a run, and its comparison with an earlier one -->
        <template v-if="currentRun">
          <h3 class="mt-7 mb-1 text-base font-semibold text-foreground">
            {{ t('evalSuiteSettings.runDetailTitle', { date: formatDate(currentRun.created_at) }) }}
          </h3>
          <Alert v-if="currentRun.error" variant="destructive" class="mb-3">
            <CircleAlertIcon />
            <AlertDescription>{{ currentRun.error }}</AlertDescription>
          </Alert>
          <div class="mt-2 mb-3 flex flex-wrap items-center gap-3">
            <span class="text-sm">{{ t('evalSuiteSettings.compareWith') }}</span>
            <div class="flex w-full max-w-[320px] items-center gap-1">
              <Select v-model="compareId">
                <SelectTrigger class="w-full" :aria-label="t('evalSuiteSettings.compareWith')">
                  <SelectValue :placeholder="t('evalSuiteSettings.comparePlaceholder')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="o in compareOptions" :key="o.value" :value="o.value">{{ o.label }}</SelectItem>
                </SelectContent>
              </Select>
              <Button v-if="compareId" variant="ghost" size="icon-sm" :aria-label="t('pilotage.clear')"
                @click="compareId = ''">
                <XIcon />
              </Button>
            </div>
          </div>

          <div v-if="comparison" class="overflow-x-auto rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{{ t('evalSuiteSettings.columns.question') }}</TableHead>
                  <TableHead>{{ t('evalSuiteSettings.columns.before') }}</TableHead>
                  <TableHead>{{ t('evalSuiteSettings.columns.after') }}</TableHead>
                  <TableHead>{{ t('evalSuiteSettings.columns.change') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="row in comparison" :key="row.key">
                  <TableCell class="max-w-[420px] whitespace-normal">{{ row.question }}</TableCell>
                  <TableCell>{{ gradeLabel(row.before) }}</TableCell>
                  <TableCell>{{ gradeLabel(row.after) }}</TableCell>
                  <TableCell>
                    <Badge :variant="tagVariant(changeTheme(row.change))">
                      {{ t(`evalSuiteSettings.change.${row.change}`) }}
                    </Badge>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>

          <div v-else class="overflow-x-auto rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead class="w-10">#</TableHead>
                  <TableHead>{{ t('evalSuiteSettings.columns.question') }}</TableHead>
                  <TableHead>{{ t('evalSuiteSettings.columns.sources') }}</TableHead>
                  <TableHead>{{ t('evalSuiteSettings.columns.coverage') }}</TableHead>
                  <TableHead>{{ t('evalSuiteSettings.columns.judge') }}</TableHead>
                  <TableHead>{{ t('evalSuiteSettings.columns.time') }}</TableHead>
                  <TableHead />
                </TableRow>
              </TableHeader>
              <TableBody>
                <template v-for="row in currentRun.results || []" :key="row.id">
                  <TableRow class="cursor-pointer" :aria-expanded="expanded.includes(row.id)"
                    :data-state="expanded.includes(row.id) ? 'selected' : undefined" @click="toggleRow(row.id)">
                    <TableCell>
                      <ChevronDownIcon class="inline size-3.5 text-muted-foreground transition-transform"
                        :class="{ '-rotate-90': !expanded.includes(row.id) }" />
                      {{ row.position + 1 }}
                    </TableCell>
                    <TableCell class="max-w-[420px] whitespace-normal">
                      <span class="line-clamp-2">{{ row.question }}</span>
                    </TableCell>
                    <TableCell>
                      <Badge v-if="row.source_hit !== null" :variant="row.source_hit ? 'success' : 'destructive'">
                        {{ row.source_hit ? t('evalSuiteSettings.found') : t('evalSuiteSettings.missing') }}
                      </Badge>
                      <span v-else class="text-muted-foreground">–</span>
                    </TableCell>
                    <TableCell>{{ row.coverage === null ? '–' : percent(row.coverage, 1) }}</TableCell>
                    <TableCell>
                      <GsTooltip v-if="row.judge_score !== null" :content="row.judge_reason || '–'">
                        <span>{{ row.judge_score }} / 5</span>
                      </GsTooltip>
                      <span v-else class="text-muted-foreground">–</span>
                    </TableCell>
                    <TableCell>{{ seconds(row.duration_ms) }}</TableCell>
                    <TableCell>
                      <Badge v-if="row.error" variant="destructive">{{ t('evalSuiteSettings.failed') }}</Badge>
                    </TableCell>
                  </TableRow>
                  <TableRow v-if="expanded.includes(row.id)" class="hover:bg-transparent">
                    <TableCell :colspan="7" class="whitespace-normal bg-muted/40 px-4 py-3">
                      <p v-if="row.error" class="text-destructive">{{ row.error }}</p>
                      <p class="mt-2 mb-0.5 text-sm font-semibold text-muted-foreground">{{ t('evalSuiteSettings.answer') }}</p>
                      <p class="whitespace-pre-wrap break-words">{{ row.answer || '–' }}</p>
                      <p class="mt-2 mb-0.5 text-sm font-semibold text-muted-foreground">{{ t('evalSuiteSettings.sourcesFound') }}</p>
                      <p class="whitespace-pre-wrap break-words">{{ row.sources.length ? row.sources.join(' · ') : '–' }}</p>
                      <template v-if="row.judge_reason">
                        <p class="mt-2 mb-0.5 text-sm font-semibold text-muted-foreground">{{ t('evalSuiteSettings.judgeReason') }}</p>
                        <p class="whitespace-pre-wrap break-words">{{ row.judge_reason }}</p>
                      </template>
                    </TableCell>
                  </TableRow>
                </template>
              </TableBody>
            </Table>
          </div>
        </template>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { useI18n } from 'vue-i18n'
import {
  ChartColumnIcon, ChevronDownIcon, ChevronLeftIcon, CircleAlertIcon, CircleHelpIcon, CirclePlayIcon,
  ClipboardCheckIcon, PlusIcon, Trash2Icon, UploadIcon, XIcon,
} from '@lucide/vue'
import GsSearchSelect from '@/components/gs/GsSearchSelect.vue'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import {
  Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow,
} from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { confirmDialog } from '@/lib/confirm'
import { tagVariant } from '@/lib/tagVariant'
import { matchesResourceQuery } from '@/utils/resourceListSearch'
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

// La recherche vient de la barre de la page Pilotage ; elle filtre la liste des jeux de test.
const props = withDefaults(defineProps<{ query?: string }>(), { query: '' })
const emit = defineEmits<{ editing: [value: boolean]; clearQuery: [] }>()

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
const filteredSets = computed(() => sets.value.filter((set) => matchesResourceQuery({ name: set.name }, props.query)))

const loadSets = async () => {
  loadingSets.value = true
  try {
    const res = await listEvalSets()
    sets.value = res?.data || []
  } catch (error: any) {
    toast.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
  } finally {
    loadingSets.value = false
  }
}

const removeSet = async (id: string) => {
  try {
    await deleteEvalSet(id)
    toast.success(t('evalSuiteSettings.deleted'))
    await loadSets()
  } catch (error: any) {
    toast.error(t('evalSuiteSettings.saveFailed', { message: error?.message || '' }))
  }
}

const askRemove = (set: EvalSet) => {
  void confirmDialog({
    title: t('evalSuiteSettings.deleteConfirm'),
    body: set.name,
    confirmText: t('evalSuiteSettings.delete'),
    destructive: true,
    onConfirm: () => removeSet(set.id),
  })
}

// Editor of one set.
interface Draft { id: string; name: string; agent_id: string; cases: DraftCase[] }
const editing = ref(false)
watch(editing, (value) => emit('editing', value))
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
    toast.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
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
    toast.warning(t('evalSuiteSettings.csvEmpty'))
    return
  }
  const kept = draft.cases.filter((c) => c.question.trim())
  const room = MAX_EVAL_CASES - kept.length
  draft.cases = [...kept, ...rows.slice(0, room).map(toDraftCase)]
  toast.success(t('evalSuiteSettings.csvImported', { count: Math.min(rows.length, room) }))
}

const saveSet = async () => {
  saving.value = true
  try {
    const body = payload()
    const res = draft.id ? await updateEvalSet(draft.id, body) : await createEvalSet(body)
    fillDraft(res.data)
    toast.success(t('evalSuiteSettings.saved'))
    await loadRuns()
  } catch (error: any) {
    toast.error(t('evalSuiteSettings.saveFailed', { message: error?.message || '' }))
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

const toggleRow = (id: string) => {
  expanded.value = expanded.value.includes(id) ? expanded.value.filter((k) => k !== id) : [...expanded.value, id]
}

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
    if (!quiet) toast.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
  } finally {
    loadingRuns.value = false
    schedulePoll()
  }
}

const startRun = async () => {
  starting.value = true
  try {
    const res = await startEvalRun(draft.id, useJudge.value)
    toast.success(t('evalSuiteSettings.runStarted'))
    currentRun.value = res.data
    await loadRuns(true)
  } catch (error: any) {
    toast.error(t('evalSuiteSettings.runFailed', { message: error?.message || '' }))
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
    toast.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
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
    toast.error(t('evalSuiteSettings.loadFailed', { message: error?.message || '' }))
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
