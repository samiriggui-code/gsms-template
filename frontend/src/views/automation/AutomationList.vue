<template>
  <main class="automation-page gs-ui flex h-full min-h-0 min-w-0 flex-1 flex-col px-7 pt-5 text-foreground max-[720px]:overflow-x-hidden max-[720px]:overflow-y-auto max-[720px]:px-4 max-[720px]:pt-4">
    <header class="mb-4 flex shrink-0 flex-col gap-1" style="--wails-draggable: drag">
      <div class="flex flex-wrap items-center gap-3" style="--wails-draggable: drag">
        <h1 class="m-0 mr-auto flex min-w-0 items-center gap-2.5 text-2xl font-semibold tracking-tight text-foreground md:text-3xl" style="--wails-draggable: drag">
          <span class="inline-flex size-9 shrink-0 items-center justify-center rounded-lg border bg-card text-muted-foreground shadow-xs">
            <ResourceIcon type="automation" :size="18" />
          </span>
          {{ t('automation.title') }}
        </h1>
        <div class="flex max-w-full min-w-0 flex-wrap items-center gap-2" style="--wails-draggable: no-drag">
          <Button size="sm" class="automation-page__add shrink-0" @click="startCreate"><Plus />{{ t('automation.add') }}</Button>
        </div>
      </div>
      <p class="m-0 text-sm text-muted-foreground" style="--wails-draggable: drag">{{ t('automation.description') }}</p>
    </header>

    <!-- Barre commune des pages de ressources : onglets, Liste / Grille, recherche. -->
    <GsResourceToolbar v-model:tab="statusTabModel" v-model:view="viewMode" v-model:search="query"
      class="automation-page__toolbar mb-3" style="--wails-draggable: no-drag"
      :tabs="statusTabs" :tabs-label="t('automation.tabs.label')" :search-placeholder="t('menu.search')" />

    <div v-if="loading" class="loading-container flex justify-center py-10">
      <Spinner />
    </div>

    <section v-else class="automation-page__main min-h-0 flex-1 overflow-x-hidden overflow-y-auto pb-8 max-[720px]:flex-none max-[720px]:overflow-visible">
      <!-- Modèles prêts à l'emploi (views/espace-ia) -->
      <AutomationTemplates @use="openTemplate" />
      <div v-if="automations.length > 0 && filtered.length === 0" class="empty-state flex flex-col items-center gap-3 py-20">
        <Empty><EmptyDescription>{{ t('common.noResult') }}</EmptyDescription></Empty>
        <Button variant="outline" @click="clearFilters">{{ t('common.clear') }}</Button>
      </div>
      <!-- Vue Liste : une ligne compacte par automatisation, mêmes actions que la carte. -->
      <Card v-else-if="viewMode === 'list' && automations.length > 0" class="automation-list gap-0 overflow-hidden py-0 shadow-xs">
        <ul class="m-0 list-none divide-y p-0">
          <Item v-for="item in filtered" :key="item.id" as="li" size="sm"
            class="automation-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50"
            :class="{ 'is-paused': !item.enabled }" @click="openDetail(item)">
            <button type="button" class="automation-row__open flex min-w-0 flex-1 cursor-pointer items-center gap-3 border-0 bg-transparent p-0 text-left text-inherit focus-visible:rounded-sm focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring"
              :aria-label="item.name">
              <span class="inline-flex size-7 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground" aria-hidden="true"><Clock class="size-3.5" /></span>
              <span class="min-w-0 flex-1">
                <span class="block truncate text-sm font-medium leading-snug text-foreground" :title="item.name">{{ item.name }}</span>
                <span class="mt-0.5 block truncate text-xs" :class="item.enabled ? 'text-muted-foreground' : 'text-muted-foreground/70'">
                  {{ describeTrigger(item.trigger, t, locale) }}
                  <template v-if="!item.enabled && item.paused_reason"><span class="opacity-60"> · </span><span class="text-warning" :title="item.paused_reason">{{ item.paused_reason }}</span></template>
                </span>
              </span>
            </button>
            <div class="flex shrink-0 items-center gap-2 text-xs text-muted-foreground max-[720px]:hidden">
              <span v-if="item.enabled && item.next_run_at" class="whitespace-nowrap">
                {{ t('automation.nextRunAt', { time: formatInZone(item.next_run_at, item.trigger.timezone, locale) }) }}
              </span>
              <AutomationStatusTag :status="item.active_run_status || item.last_run_status" />
            </div>
            <!-- Les actions de la ligne n'ouvrent pas le détail. -->
            <div class="flex shrink-0 items-center gap-1" @click.stop>
              <span v-if="hasEndedOnceSchedule(item)" class="shrink-0 rounded-full border px-2 py-0.5 text-xs text-muted-foreground" :title="t('automation.scheduleEndedHint')">
                {{ t('automation.scheduleEnded') }}
              </span>
              <span v-else class="automation-row__status inline-flex shrink-0 items-center gap-1.5 text-xs font-medium"
                :class="item.enabled ? 'is-enabled text-success' : 'text-muted-foreground'">
                <Spinner v-if="busy.has(item.id)" class="size-3" />
                <span aria-hidden="true" class="max-[720px]:hidden">{{ item.enabled ? t('common.on') : t('automation.paused') }}</span>
                <Switch :model-value="item.enabled" :aria-label="`${item.name} · ${t('automation.fields.enabled')}`"
                  :disabled="busy.has(item.id)" class="data-[state=checked]:bg-success disabled:cursor-wait"
                  @update:model-value="toggle(item)" />
              </span>
              <div class="flex gap-0.5 opacity-0 transition-opacity group-hover/row:opacity-100 group-focus-within/row:opacity-100 [@media(hover:none)]:opacity-100">
                <GsConfirm :content="t('automation.runConfirm', { name: item.name })" :confirm-text="t('automation.actions.runNow')" :cancel-text="t('common.cancel')" @confirm="runNow(item)">
                  <Button variant="ghost" size="icon-sm" class="size-7 text-muted-foreground" :title="t('automation.actions.runNow')"
                    :aria-label="`${item.name} · ${t('automation.actions.runNow')}`" :disabled="busy.has(item.id)">
                    <Play />
                  </Button>
                </GsConfirm>
                <Button variant="ghost" size="icon-sm" class="size-7 text-muted-foreground" :title="t('common.edit')"
                  :aria-label="`${item.name} · ${t('common.edit')}`" @click="openEditor(item)">
                  <Pencil />
                </Button>
                <GsConfirm :content="t('automation.deleteBody', { name: item.name })" :confirm-text="t('common.delete')" :cancel-text="t('common.cancel')" destructive @confirm="remove(item)">
                  <Button variant="ghost" size="icon-sm" class="size-7 text-muted-foreground hover:text-destructive" :title="t('common.delete')"
                    :aria-label="`${item.name} · ${t('common.delete')}`" :disabled="busy.has(item.id)">
                    <Trash2 />
                  </Button>
                </GsConfirm>
              </div>
            </div>
          </Item>
        </ul>
      </Card>
      <div v-else class="automation-grid grid grid-cols-[repeat(auto-fill,minmax(min(100%,320px),1fr))] gap-3">
        <Card v-for="item in filtered" :key="item.id" class="automation-card group/card relative min-h-[148px] gap-2 p-4 shadow-xs transition-colors hover:bg-accent/50" :class="{ 'is-paused': !item.enabled }">
          <!-- Toute la carte ouvre le détail ; les boutons passent au-dessus de cette couche. -->
          <button type="button" class="automation-card__open absolute inset-0 cursor-pointer rounded-[inherit] border-0 bg-transparent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :aria-label="item.name" @click="openDetail(item)" />
          <div class="pointer-events-none relative flex min-h-7 items-center gap-2.5">
            <span class="inline-flex size-7 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground" aria-hidden="true"><Clock class="size-3.5" /></span>
            <h3 class="m-0 min-w-0 flex-1 truncate text-sm font-medium leading-snug text-foreground" :title="item.name">{{ item.name }}</h3>
            <div class="pointer-events-auto flex gap-0.5 opacity-0 transition-opacity group-hover/card:opacity-100 group-focus-within/card:opacity-100 [@media(hover:none)]:opacity-100">
              <GsConfirm :content="t('automation.runConfirm', { name: item.name })" :confirm-text="t('automation.actions.runNow')" :cancel-text="t('common.cancel')" @confirm="runNow(item)">
                <Button variant="ghost" size="icon-sm" class="size-7 text-muted-foreground" :title="t('automation.actions.runNow')"
                  :aria-label="`${item.name} · ${t('automation.actions.runNow')}`" :disabled="busy.has(item.id)">
                  <Play />
                </Button>
              </GsConfirm>
              <Button variant="ghost" size="icon-sm" class="size-7 text-muted-foreground" :title="t('common.edit')"
                :aria-label="`${item.name} · ${t('common.edit')}`" @click="openEditor(item)">
                <Pencil />
              </Button>
              <GsConfirm :content="t('automation.deleteBody', { name: item.name })" :confirm-text="t('common.delete')" :cancel-text="t('common.cancel')" destructive @confirm="remove(item)">
                <Button variant="ghost" size="icon-sm" class="size-7 text-muted-foreground hover:text-destructive" :title="t('common.delete')"
                  :aria-label="`${item.name} · ${t('common.delete')}`" :disabled="busy.has(item.id)">
                  <Trash2 />
                </Button>
              </GsConfirm>
            </div>
          </div>
          <p class="pointer-events-none relative m-0 truncate text-sm leading-normal" :class="item.enabled ? 'text-muted-foreground' : 'text-muted-foreground/70'">{{ describeTrigger(item.trigger, t, locale) }}</p>
          <p v-if="!item.enabled && item.paused_reason" class="pointer-events-none relative m-0 truncate text-sm text-warning" :title="item.paused_reason">
            {{ item.paused_reason }}
          </p>
          <div class="pointer-events-none relative mt-auto flex items-center justify-between gap-2">
            <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1.5 text-xs text-muted-foreground">
              <span v-if="item.enabled && item.next_run_at">
                {{ t('automation.nextRunAt', { time: formatInZone(item.next_run_at, item.trigger.timezone, locale) }) }}
              </span>
              <AutomationStatusTag :status="item.active_run_status || item.last_run_status" />
            </div>
            <span v-if="hasEndedOnceSchedule(item)" class="pointer-events-auto shrink-0 rounded-full border px-2 py-0.5 text-xs text-muted-foreground" :title="t('automation.scheduleEndedHint')">
              {{ t('automation.scheduleEnded') }}
            </span>
            <span v-else class="automation-card__status pointer-events-auto inline-flex shrink-0 items-center gap-1.5 text-xs font-medium"
              :class="item.enabled ? 'is-enabled text-success' : 'text-muted-foreground'">
              <Spinner v-if="busy.has(item.id)" class="size-3" />
              <span aria-hidden="true">{{ item.enabled ? t('common.on') : t('automation.paused') }}</span>
              <Switch :model-value="item.enabled" :aria-label="`${item.name} · ${t('automation.fields.enabled')}`"
                :disabled="busy.has(item.id)" class="data-[state=checked]:bg-success disabled:cursor-wait"
                @update:model-value="toggle(item)" />
            </span>
          </div>
        </Card>
        <Button type="button" variant="outline" class="automation-card automation-card--add h-auto min-h-[148px] flex-col gap-1 whitespace-normal rounded-xl border-dashed bg-transparent p-4 text-center font-normal text-muted-foreground shadow-none hover:bg-accent/50 hover:text-foreground dark:bg-transparent" @click="startCreate">
          <span class="mb-1 inline-flex size-8 items-center justify-center rounded-lg bg-muted" aria-hidden="true"><Plus class="size-4" /></span>
          <span class="text-sm font-medium">{{ t('automation.add') }}</span>
          <span class="text-xs">{{ t('automation.addHint') }}</span>
        </Button>
      </div>
    </section>

    <AssistantCreateDialog v-model:visible="assistantCreateVisible" kind="automation" @manual="openEditor(null)" />
    <AutomationEditor v-model:visible="editorVisible" :automation="editing" :draft="draft" @saved="onSaved" />
    <AutomationDetail v-model:visible="detailVisible" :automation="detail"
      :focus-run-id="focusRunId" @changed="onSaved" @edit="openEditor" />
  </main>
</template>

<script setup lang="ts">
import GsResourceToolbar from '@/components/gs/GsResourceToolbar.vue'
import { useResourceViewMode } from '@/composables/useResourceViewMode'
import { Item } from '@/components/ui/item'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Clock, Pencil, Play, Plus, Trash2 } from '@lucide/vue'
import { Empty, EmptyDescription } from '@/components/ui/empty'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import { toast } from 'vue-sonner'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  deleteAutomation,
  getAutomation,
  listAutomations,
  pauseAutomation,
  resumeAutomation,
  runAutomationNow,
  type Automation,
} from '@/api/automation'
import { describeTrigger, formatInZone, hasEndedOnceSchedule } from '@/utils/automationSchedule'
import { useAssistantDataChange } from '@/utils/assistantDataChange'
import AutomationEditor from './AutomationEditor.vue'
import AutomationDetail from './AutomationDetail.vue'
import AutomationStatusTag from './AutomationStatusTag.vue'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import AssistantCreateDialog from '@/components/assistant/AssistantCreateDialog.vue'
import AutomationTemplates from '@/views/espace-ia/AutomationTemplates.vue'
import type { AutomationInput } from '@/api/automation'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

const automations = ref<Automation[]>([])
const loading = ref(true)
const query = ref('')
const busy = ref(new Set<string>())
const editorVisible = ref(false)
const assistantCreateVisible = ref(false)
function startCreate() {
  assistantCreateVisible.value = true
}
const editing = ref<Automation | null>(null)
const detailVisible = ref(false)
const detail = ref<Automation | null>(null)
const focusRunId = ref('')
let loadVersion = 0
let poll: ReturnType<typeof setTimeout> | undefined
let disposed = false

// Affichage en liste ou en grille, mémorisé dans ce navigateur.
const viewMode = useResourceViewMode('automations', 'grid')

// Onglets : toutes, actives, en pause (d'après le champ `enabled` déjà chargé).
type StatusTab = 'all' | 'active' | 'paused'
const statusTab = ref<StatusTab>('all')
const statusTabs = computed(() => [
  { value: 'all', label: t('automation.tabs.all'), count: automations.value.length },
  { value: 'active', label: t('automation.tabs.active'), count: automations.value.filter((a) => a.enabled).length },
  { value: 'paused', label: t('automation.paused'), count: automations.value.filter((a) => !a.enabled).length },
])
const statusTabModel = computed({
  get: () => statusTab.value as string,
  set: (value: string) => { statusTab.value = value === 'active' || value === 'paused' ? value : 'all' },
})

const filtered = computed(() => {
  const tab = statusTab.value
  const byStatus = tab === 'all' ? automations.value
    : automations.value.filter((a) => (tab === 'active' ? a.enabled : !a.enabled))
  const q = query.value.trim().toLowerCase()
  if (!q) return byStatus
  return byStatus.filter((a) =>
    a.name.toLowerCase().includes(q) || a.instruction.toLowerCase().includes(q))
})

function clearFilters() {
  query.value = ''
  statusTab.value = 'all'
}

function schedulePoll() {
  clearTimeout(poll)
  if (!disposed) poll = setTimeout(() => { void load(true) }, 5000)
}

async function load(silent = false) {
  if (disposed) return
  clearTimeout(poll)
  const version = ++loadVersion
  try {
    const res = await listAutomations()
    if (version !== loadVersion) return
    automations.value = res.data ?? []
    if (detail.value) {
      const fresh = automations.value.find(item => item.id === detail.value?.id)
      if (fresh) detail.value = fresh
      else {
        detailVisible.value = false
        detail.value = null
      }
    }
  } catch (e: any) {
    if (version === loadVersion && !silent) toast.error(e?.message || t('common.operationFailed'))
  } finally {
    if (version === loadVersion) {
      loading.value = false
      schedulePoll()
    }
  }
}

useAssistantDataChange(() => { void load() }, { areas: ['automation'] })
onBeforeUnmount(() => {
  disposed = true
  ++loadVersion
  clearTimeout(poll)
})

function replace(item: Automation) {
  const index = automations.value.findIndex((a) => a.id === item.id)
  if (index >= 0) automations.value.splice(index, 1, item)
  else automations.value.unshift(item)
  if (detail.value?.id === item.id) detail.value = item
}

function onSaved(item: Automation) {
  replace(item)
  void load(true)
}

// Brouillon prérempli par un modèle ; vide pour une création ordinaire.
const draft = ref<AutomationInput | null>(null)

function openTemplate(input: AutomationInput) {
  editing.value = null
  draft.value = input
  detailVisible.value = false
  editorVisible.value = true
}

function openEditor(item: Automation | null) {
  editing.value = item
  draft.value = null
  detailVisible.value = false
  editorVisible.value = true
}

function openDetail(item: Automation, runId = '') {
  detail.value = item
  focusRunId.value = runId
  detailVisible.value = true
}

// Notifications link to /platform/automations/:id?run=…; the detail opens
// over the list and the URL drops back to the list.
async function openFromRoute() {
  const id = typeof route.params.automationId === 'string' ? route.params.automationId : ''
  if (!id) return
  const runId = typeof route.query.run === 'string' ? route.query.run : ''
  let item = automations.value.find((a) => a.id === id)
  if (!item) {
    try {
      item = (await getAutomation(id)).data
    } catch {
      toast.warning(t('automation.messages.notFound'))
    }
  }
  if (item) openDetail(item, runId)
  const rest = { ...route.query }
  delete rest.run
  void router.replace({ name: 'automationList', query: rest })
}

watch(() => route.params.automationId, () => {
  if (!loading.value) void openFromRoute()
})

watch(detailVisible, (open) => {
  if (!open) focusRunId.value = ''
})

async function toggle(item: Automation) {
  if (busy.value.has(item.id)) return
  if (hasEndedOnceSchedule(item)) {
    toast.warning(t('automation.scheduleEndedHint'))
    return
  }
  busy.value.add(item.id)
  try {
    const res = item.enabled ? await pauseAutomation(item.id) : await resumeAutomation(item.id)
    onSaved(res.data)
  } catch (e: any) {
    toast.error(e?.message || t('common.operationFailed'))
  } finally {
    busy.value.delete(item.id)
  }
}

async function runNow(item: Automation) {
  if (busy.value.has(item.id)) return
  busy.value.add(item.id)
  try {
    const res = await runAutomationNow(item.id)
    toast.success(t('automation.messages.queued'))
    openDetail(item, res.data?.id ?? '')
    void load(true)
  } catch (e: any) {
    toast.error(e?.message || t('common.operationFailed'))
  } finally {
    busy.value.delete(item.id)
  }
}

async function remove(item: Automation) {
  if (busy.value.has(item.id)) return
  busy.value.add(item.id)
  try {
    await deleteAutomation(item.id)
    ++loadVersion
    schedulePoll()
    automations.value = automations.value.filter((a) => a.id !== item.id)
    if (detail.value?.id === item.id) detailVisible.value = false
    toast.success(t('common.deleteSuccess'))
  } catch (e: any) {
    toast.error(e?.message || t('common.deleteFailed'))
  } finally {
    busy.value.delete(item.id)
  }
}

onMounted(async () => {
  await load()
  await openFromRoute()
})
</script>
