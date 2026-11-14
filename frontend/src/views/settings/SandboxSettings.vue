<template>
  <div class="gs-ui sandbox-settings">
    <div class="section-header">
      <div class="section-header__top">
        <div class="section-header__main">
          <div class="section-header__titlewrap">
            <h2>{{ $t('settings.sandbox.title') }}</h2>
            <Popover>
              <PopoverTrigger as-child>
                <button type="button" class="hint-trigger"
                  :aria-label="$t('settings.sandbox.pageHintTitle')">
                  <CircleHelp class="size-4" aria-hidden="true" />
                </button>
              </PopoverTrigger>
              <PopoverContent align="start" class="gs-ui w-auto max-w-[min(380px,calc(100vw-64px))] p-3">
                <div class="hint-popover">
                  <p class="hint-popover__title">{{ $t('settings.sandbox.pageHintTitle') }}</p>
                  <p class="hint-popover__text">{{ $t('settings.sandbox.pageHint') }}</p>
                  <a class="hint-popover__link" :href="sandboxGuideUrl" target="_blank" rel="noopener noreferrer">
                    {{ $t('settings.sandbox.viewClusterGuide') }}
                    <ExternalLink class="size-3.5" aria-hidden="true" />
                  </a>
                </div>
              </PopoverContent>
            </Popover>
          </div>
        </div>
        <div class="header-actions">
          <Button v-if="canCreateOnTab" variant="ghost" class="header-action" @click="openCreate">
            <Plus />
            {{ $t('settings.sandbox.addConfig') }}
          </Button>
        </div>
      </div>
      <p class="section-description">{{ $t('settings.sandbox.description') }}</p>
    </div>

    <!--
      Workspace-wide kill switch. It used to be a text button next to the type
      tabs, where it read as a filter action; as a labelled switch row it is
      clearly a persistent workspace setting instead.
    -->
    <div class="setting-row">
      <div class="setting-info">
        <label for="sandbox-scripts-switch">{{ $t('settings.sandbox.scriptPolicyLabel') }}</label>
        <p class="desc">{{ $t('settings.sandbox.scriptPolicyDesc') }}</p>
      </div>
      <div class="setting-control gap-2">
        <!--
          Only switching execution off needs a confirmation, and binding the value
          one-way means the switch cannot flip until the change is accepted.
        -->
        <Spinner v-if="policySaving" class="text-muted-foreground" />
        <Switch id="sandbox-scripts-switch" :model-value="!workspaceScriptsDisabled" :disabled="policySaving"
          @update:model-value="onScriptsSwitch" />
      </div>
    </div>

    <div class="sandbox-tabs-row">
      <Tabs :model-value="activeType" class="sandbox-type-tabs min-w-0 flex-1 gap-0"
        @update:model-value="(value) => { activeType = String(value) }">
        <TabsList class="h-auto w-auto min-w-0 justify-start gap-6 overflow-x-auto rounded-none bg-transparent p-0 [scrollbar-width:none]">
          <TabsTrigger value="all" :class="tabTriggerClass">
            <List class="sandbox-tab-icon" />
            {{ $t('common.all') }}<span class="sandbox-tab-count">{{ records.length }}</span>
          </TabsTrigger>
          <TabsTrigger v-for="type in backendTypes" :key="type" :value="type" :class="tabTriggerClass">
            <span class="sandbox-tab-label"><SandboxBackendBadge :type="type" size="xs" /></span>
            {{ backendLabel(type) }}<span class="sandbox-tab-count">{{ countByType(type) }}</span>
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <GsSearchInput v-model="searchQuery" class="sandbox-search" :placeholder="$t('menu.search')"
        :aria-label="$t('menu.search')" />
    </div>

    <div class="sandbox-list-scroll">
      <div class="sandbox-list-loading">
        <div v-if="loading" class="flex justify-center py-10">
          <Spinner class="size-5 text-muted-foreground" />
        </div>
        <Alert v-if="!loading && dockerTabDisabled && filteredRecords.length > 0"
          class="sandbox-docker-banner border-warning/40 bg-warning/10">
          <TriangleAlert class="text-warning" />
          <AlertTitle>{{ $t('settings.sandbox.dockerDisabledAlert') }}</AlertTitle>
          <AlertDescription><p>{{ $t('settings.sandbox.dockerDisabledHint') }}</p></AlertDescription>
        </Alert>
        <div v-if="!loading && dockerTabDisabled && filteredRecords.length === 0" class="sandbox-docker-disabled">
          <Empty><EmptyDescription>{{ $t('settings.sandbox.dockerDisabledAlert') }}</EmptyDescription></Empty>
          <p class="sandbox-empty-hint">{{ $t('settings.sandbox.dockerDisabledHint') }}</p>
        </div>
        <div v-else-if="!loading && filteredRecords.length" class="sandbox-grid">
          <div v-for="record in filteredRecords" :key="record.id" class="sandbox-card"
            :class="[`sandbox-card--${record.sandbox_type}`, { 'sandbox-card--clickable': !isLegacyRecord(record) }]"
            :role="isLegacyRecord(record) ? undefined : 'button'"
            :tabindex="isLegacyRecord(record) ? undefined : 0"
            @click="openCard(record)" @keydown.enter.self="openCard(record)" @keydown.space.self.prevent="openCard(record)">
            <SandboxBackendBadge :type="record.sandbox_type" />
            <div class="sandbox-card__body">
              <div class="sandbox-card__header">
                <h3 class="sandbox-card__title" :title="record.name">{{ record.name }}</h3>
                <Badge v-if="isLegacyRecord(record)" variant="warning">
                  {{ $t('settings.sandbox.legacyConfig') }}
                </Badge>
                <div class="sandbox-card__actions" @click.stop @keydown.stop>
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button variant="ghost" size="icon-sm" class="sandbox-card__more"
                        :aria-label="$t('modelCatalog.more')">
                        <Ellipsis />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem v-for="opt in cardMenu(record)" :key="opt.value"
                        :variant="opt.theme === 'error' ? 'destructive' : 'default'"
                        @select="onMenuAction(opt.value, record)">
                        {{ opt.content }}
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>
              </div>
              <div class="sandbox-card__subtitle">
                <span class="sandbox-card__type">{{ backendLabel(record.sandbox_type) }}</span>
                <template v-if="record.description">
                  <span class="sandbox-card__sep">·</span>
                  <span class="sandbox-card__desc" :title="record.description">{{ record.description }}</span>
                </template>
              </div>
              <div v-if="targetSummary(record)" class="sandbox-card__url" :title="targetSummary(record)">
                {{ targetSummary(record) }}
              </div>
              <ul v-if="cardWarnings[record.id]?.length" class="sandbox-card__warnings">
                <li v-for="item in cardWarnings[record.id]" :key="item.key">
                  <CircleAlert class="size-3 shrink-0" aria-hidden="true" />
                  <span>{{ item.text }}</span>
                </li>
              </ul>
            </div>
          </div>
        </div>
        <div v-else-if="!loading" class="sandbox-empty">
          <Empty>
            <EmptyDescription>{{ $t(records.length === 0 ? 'settings.sandbox.noConfigs' : 'common.noResult') }}</EmptyDescription>
          </Empty>
        </div>
      </div>
    </div>

    <SandboxConfigEditorDrawer v-model:visible="showEditor" :record="editingRecord"
      :preset-type="createPresetType"
      @saved="load" />

    <!--
      Same SettingDrawer chrome as the skill editor. The list is chat sessions
      that still hold a live sandbox for this config — their titles often look
      like skill names, so the section label has to say "session".
    -->
    <SettingDrawer
      v-model:visible="showInventory"
      :title="$t('settings.sandbox.inventoryTitle')"
      :description="inventorySubtitle"
      width="400px"
      :resizable="false"
      storage-key="setting-drawer:width:sandbox-inventory"
      :hide-footer="inventoryNotice !== 'unverifiable'"
    >
      <div v-if="inventoryLoading" class="flex justify-center py-6">
        <Spinner class="size-5 text-muted-foreground" />
      </div>
      <div v-else class="gs-ui">
        <div v-if="inventoryNotice === 'blocked'" class="inventory-banner">
          <Alert class="border-warning/40 bg-warning/10">
            <TriangleAlert class="text-warning" />
            <AlertTitle>{{ $t('settings.sandbox.sandboxesStillLive', { count: inventory?.sandbox_count ?? 0 }) }}</AlertTitle>
            <AlertDescription>
              <p>{{ $t('settings.sandbox.blockedHint') }}</p>
              <p v-if="inventory?.user_sandbox_count" class="section-help">
                {{ $t('settings.sandbox.userSandboxesInInventory', { count: inventory.user_sandbox_count }) }}
              </p>
            </AlertDescription>
          </Alert>
        </div>
        <div v-else-if="inventory?.unverifiable" class="inventory-banner">
          <Alert class="border-warning/40 bg-warning/10">
            <TriangleAlert class="text-warning" />
            <AlertTitle class="line-clamp-none">{{ $t('settings.sandbox.inventoryUnverifiableHint') }}</AlertTitle>
          </Alert>
        </div>

        <section class="setting-drawer__section inventory-section">
          <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.inventorySessions') }}</h4>
          <ul v-if="inventorySessions.length" class="inventory-list">
            <li v-for="id in inventorySessions" :key="id">
              <button type="button" class="inventory-row" @click="openSession(id)">
                <span class="inventory-row__text">
                  <span class="inventory-row__title" :title="id">{{ sessionTitle(id) }}</span>
                  <span class="inventory-row__meta">{{ $t('settings.sandbox.inventorySessionKind') }}</span>
                </span>
                <ChevronRight class="inventory-row__chevron size-4" aria-hidden="true" />
              </button>
            </li>
          </ul>
          <p v-else class="inventory-empty">
            {{ $t('settings.sandbox.inventoryEmpty') }}
          </p>
        </section>

        <section v-if="inventoryAgents.length" class="setting-drawer__section inventory-section">
          <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.inventoryAgentsTitle') }}</h4>
          <p class="inventory-agents">{{ inventoryAgents.join('、') }}</p>
        </section>

        <section v-if="showUserSandboxes" class="setting-drawer__section inventory-section">
          <h4 class="setting-drawer__section-title">{{ $t('settings.sandbox.userSandboxesTitle') }}</h4>
          <div class="user-sandbox-table">
            <Table class="text-xs">
              <TableHeader>
                <TableRow>
                  <TableHead class="min-w-[120px]">{{ $t('settings.sandbox.userSandboxOwner') }}</TableHead>
                  <TableHead class="w-[88px]">{{ $t('settings.sandbox.userSandboxLiveSessions') }}</TableHead>
                  <TableHead class="w-[160px]">{{ $t('settings.sandbox.userSandboxEmptySince') }}</TableHead>
                  <TableHead class="w-[160px]">{{ $t('settings.sandbox.userSandboxReclaimAfter') }}</TableHead>
                  <TableHead class="w-[80px]">{{ $t('settings.sandbox.userSandboxRelease') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-if="userSandboxesLoading">
                  <TableCell :colspan="5" class="py-6 text-center">
                    <Spinner class="mx-auto text-muted-foreground" />
                  </TableCell>
                </TableRow>
                <template v-else-if="userSandboxes.length">
                  <TableRow v-for="row in userSandboxes" :key="row.digest">
                    <TableCell class="max-w-[160px] truncate" :title="row.owner_id || undefined">
                      {{ row.owner_id || $t('settings.sandbox.userSandboxOwnerOtherWorkspace') }}
                    </TableCell>
                    <TableCell>{{ row.live_sessions }}</TableCell>
                    <TableCell>{{ formatSandboxTime(row.empty_since) }}</TableCell>
                    <TableCell>{{ formatSandboxTime(row.reclaim_after) }}</TableCell>
                    <TableCell>
                      <Button size="sm" variant="ghost" class="h-7 px-2 text-destructive hover:text-destructive"
                        @click="askRelease(row)">
                        {{ $t('settings.sandbox.userSandboxRelease') }}
                      </Button>
                    </TableCell>
                  </TableRow>
                </template>
                <TableEmpty v-else :colspan="5">
                  <span class="text-muted-foreground">{{ $t('common.noData') }}</span>
                </TableEmpty>
              </TableBody>
            </Table>
          </div>
        </section>
      </div>

      <!--
        Force delete only surfaces where its justification is on screen: the
        occupancy could not be verified, so the admin decides with the
        unverifiable warning above the button.
      -->
      <template v-if="inventoryNotice === 'unverifiable' && inventoryRecord" #footer-right>
        <GsConfirm :content="$t('settings.sandbox.forceDeleteConfirm')"
          :confirm-text="$t('settings.sandbox.forceDelete')" :cancel-text="$t('common.cancel')" destructive
          @confirm="forceRemove(inventoryRecord)">
          <Button variant="destructive">
            {{ $t('settings.sandbox.forceDelete') }}
          </Button>
        </GsConfirm>
      </template>
    </SettingDrawer>

    <Dialog :open="releaseDialogVisible" @update:open="(v) => { if (!releasing) releaseDialogVisible = v }">
      <DialogContent class="gs-ui sm:max-w-md" :show-close-button="!releasing">
        <DialogHeader>
          <DialogTitle>{{ $t('settings.sandbox.userSandboxRelease') }}</DialogTitle>
          <DialogDescription class="user-sandbox-release-confirm">
            {{ $t('settings.sandbox.userSandboxReleaseConfirm') }}
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" :disabled="releasing" @click="releaseDialogVisible = false">
            {{ $t('common.cancel') }}
          </Button>
          <Button variant="destructive" :disabled="releasing" @click="confirmRelease">
            <Spinner v-if="releasing" />
            {{ $t('settings.sandbox.userSandboxRelease') }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { toast } from 'vue-sonner'
import { ChevronRight, CircleAlert, CircleHelp, Ellipsis, ExternalLink, List, Plus, TriangleAlert } from '@lucide/vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Empty, EmptyDescription } from '@/components/ui/empty'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import GsConfirm from '@/components/gs/GsConfirm.vue'
import GsSearchInput from '@/components/gs/GsSearchInput.vue'
import { confirmDialog } from '@/lib/confirm'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import SandboxConfigEditorDrawer from '@/components/SandboxConfigEditorDrawer.vue'
import SandboxBackendBadge from '@/components/settings/SandboxBackendBadge.vue'
import SettingDrawer from '@/components/settings/SettingDrawer.vue'
import { useConfirmDelete } from '@/components/settings/useConfirmDelete'
import { getSession } from '@/api/chat/index'
import { useDeploymentCapabilitiesStore } from '@/stores/deploymentCapabilities'
import { formatStringDate } from '@/utils'
import { docsUrl } from '@/utils/docsUrl'
import { matchesResourceQuery } from '@/utils/resourceListSearch'
import {
  deleteSandboxConfig,
  getSandboxConfigInventory,
  isNamedSandboxBackend,
  listSandboxConfigs,
  listUserSandboxes,
  NAMED_SANDBOX_BACKEND_TYPES,
  parseSandboxConflict,
  releaseUserSandbox,
  setSandboxWorkspacePolicy,
  type SandboxConfigRecord,
  type SandboxInventory,
  type UserSandbox,
} from '@/api/system'

const { t } = useI18n()
const router = useRouter()
const confirmDelete = useConfirmDelete()
const deploymentCapabilities = useDeploymentCapabilitiesStore()
const dockerBackendEnabled = computed(() =>
  deploymentCapabilities.isSupported('settings.sandbox.docker'),
)

const sandboxGuideUrl = docsUrl('sandboxDeployment')

const backendTypes = [...NAMED_SANDBOX_BACKEND_TYPES]

const dockerTabDisabled = computed(() =>
  activeType.value === 'docker' && !dockerBackendEnabled.value,
)

const canCreateOnTab = computed(() => !dockerTabDisabled.value)

const createPresetType = computed(() => {
  if (activeType.value === 'all') return ''
  if (dockerTabDisabled.value) return ''
  return activeType.value
})

const loading = ref(false)
const policySaving = ref(false)
const workspaceScriptsDisabled = ref(false)
const records = ref<SandboxConfigRecord[]>([])
const activeType = ref<string>('all')
const searchQuery = ref('')

const showEditor = ref(false)
const editingRecord = ref<SandboxConfigRecord | null>(null)

const showInventory = ref(false)
const inventoryLoading = ref(false)
const inventory = ref<SandboxInventory | null>(null)
const inventoryRecord = ref<SandboxConfigRecord | null>(null)
// Why the drawer is open: a plain look, or a delete the server refused.
const inventoryNotice = ref<'' | 'blocked' | 'unverifiable'>('')
// Agent names per config, filled in when a delete confirmation opens.
const deleteAgents = ref<Record<string, string[]>>({})

const backendLabel = (value: string) => t(`settings.sandbox.backends.${value}`)

const isLegacyRecord = (record: SandboxConfigRecord) => !isNamedSandboxBackend(record.sandbox_type)

const filteredRecords = computed(() => {
  const base = activeType.value === 'all'
    ? records.value
    : records.value.filter((r) => r.sandbox_type === activeType.value)
  return base.filter((record) => matchesResourceQuery({
    name: record.name,
    description: `${record.description || ''} ${backendLabel(record.sandbox_type)} ${targetSummary(record)}`,
  }, searchQuery.value))
})

const countByType = (type: string) =>
  records.value.filter((r) => r.sandbox_type === type && isNamedSandboxBackend(r.sandbox_type)).length

type CardMenuOption = { content: string; value: string; theme?: 'error' }

// Card click opens the connection editor. Skills live on their own settings page.
const cardMenu = (record: SandboxConfigRecord): CardMenuOption[] => {
  if (isLegacyRecord(record)) {
    return [{ content: t('common.delete'), value: 'delete', theme: 'error' }]
  }
  const options: CardMenuOption[] = [
    { content: t('common.edit'), value: 'edit' },
  ]
  if (record.sandbox_type === 'cube' || record.sandbox_type === 'e2b') {
    options.push({ content: t('settings.sandbox.viewSandboxes'), value: 'inventory' })
  }
  options.push({ content: t('common.delete'), value: 'delete', theme: 'error' })
  return options
}

const inventorySubtitle = computed(() => {
  const record = inventoryRecord.value
  if (!record) return ''
  return `${record.name} · ${backendLabel(record.sandbox_type)}`
})

const inventorySessions = computed(() => inventory.value?.session_ids || [])
const inventoryAgents = computed(() => inventory.value?.agent_names || [])
const showUserSandboxes = computed(() => inventoryRecord.value?.config?.allocation_mode === 'user')
const userSandboxes = ref<UserSandbox[]>([])
const userSandboxesLoading = ref(false)
const releaseTarget = ref<UserSandbox | null>(null)
const releaseDialogVisible = ref(false)
const releasing = ref(false)
// Onglets soulignés, comme la Boîte à outils.
const tabTriggerClass = 'relative -mb-px h-11 flex-none gap-1.5 rounded-none border-0 border-b-2 border-transparent bg-transparent px-0.5 text-muted-foreground shadow-none hover:text-foreground data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:text-foreground data-[state=active]:shadow-none dark:text-muted-foreground dark:data-[state=active]:border-primary dark:data-[state=active]:bg-transparent'

function formatSandboxTime(value?: string): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return formatStringDate(value)
}

function isUserSandboxBusy(err: unknown): boolean {
  if (typeof err !== 'object' || err === null) return false
  const body = err as { status?: number; error?: unknown; $httpStatus?: number }
  return body.status === 409 || body.$httpStatus === 409 || body.error === 'USER_SANDBOX_BUSY'
}

async function loadUserSandboxes(configId: string) {
  if (inventoryRecord.value?.config?.allocation_mode !== 'user') {
    userSandboxes.value = []
    return
  }
  userSandboxesLoading.value = true
  try {
    const res = await listUserSandboxes(configId)
    userSandboxes.value = res?.data || []
  } catch (e: any) {
    userSandboxes.value = []
    toast.error(e?.message || t('settings.sandbox.inventoryFailed'))
  } finally {
    userSandboxesLoading.value = false
  }
}

function askRelease(row: UserSandbox) {
  releaseTarget.value = row
  releaseDialogVisible.value = true
}

async function confirmRelease() {
  const row = releaseTarget.value
  const record = inventoryRecord.value
  if (!row || !record) return
  releasing.value = true
  try {
    await releaseUserSandbox(record.id, row.digest)
    releaseDialogVisible.value = false
    releaseTarget.value = null
    try {
      const res = await getSandboxConfigInventory(record.id)
      inventory.value = res?.data || inventory.value
    } catch {
      // The shared-machine table is refreshed below either way.
    }
    await loadUserSandboxes(record.id)
  } catch (e: any) {
    if (isUserSandboxBusy(e)) {
      toast.warning(t('settings.sandbox.userSandboxBusy'))
      return
    }
    toast.error(e?.message || t('settings.sandbox.inventoryFailed'))
  } finally {
    releasing.value = false
  }
}

const sessionTitles = ref<Record<string, string>>({})

function sessionTitle(id: string) {
  const title = sessionTitles.value[id]
  if (title) return title
  return t('settings.sandbox.inventoryUntitledSession')
}

async function loadSessionTitles(ids: string[]) {
  const unique = [...new Set(ids.filter(Boolean))]
  if (!unique.length) {
    sessionTitles.value = {}
    return
  }
  const next: Record<string, string> = {}
  await Promise.all(unique.map(async (id) => {
    try {
      const res: any = await getSession(id)
      next[id] = String(res?.data?.title || '').trim()
    } catch {
      next[id] = ''
    }
  }))
  sessionTitles.value = next
}

function openSession(id: string) {
  showInventory.value = false
  router.push(`/platform/chat/${encodeURIComponent(id)}`)
}

// The endpoint host is what tells two configs of the same backend apart at a
// glance, which is the whole point of allowing several of them.
function endpointHost(record: SandboxConfigRecord): string {
  const raw = record.config?.e2b?.api_url || record.config?.cube?.api_url || ''
  if (!raw) return ''
  try {
    return new URL(raw).host
  } catch {
    return raw
  }
}

// Agent references never block deletion, but the admin has to see which agents
// will start failing — otherwise the breakage is discovered mid-conversation.
// The lookup happens when the confirmation opens, so the warning appears in the
// same popup without every card probing its backend on page load.
function deleteConfirmText(record: SandboxConfigRecord): string {
  const agents = deleteAgents.value[record.id]
  if (agents?.length) {
    return t('settings.sandbox.confirmDeleteWithAgents', {
      name: record.name,
      agents: t('settings.sandbox.affectedAgents', { names: agents.join('、') }) + ' ',
    })
  }
  return t('settings.sandbox.confirmDelete', { name: record.name })
}

async function onDeleteConfirmOpen(visible: boolean, record: SandboxConfigRecord) {
  if (!visible || deleteAgents.value[record.id]) return
  try {
    const res = await getSandboxConfigInventory(record.id)
    deleteAgents.value = { ...deleteAgents.value, [record.id]: res?.data?.agent_names || [] }
  } catch {
    // An unreachable backend must not stop the admin from trying to delete.
  }
}

function openCreate() {
  if (!canCreateOnTab.value) return
  editingRecord.value = null
  showEditor.value = true
}

function openEdit(record: SandboxConfigRecord) {
  if (isLegacyRecord(record)) return
  editingRecord.value = record
  showEditor.value = true
}

function openCard(record: SandboxConfigRecord) {
  openEdit(record)
}

// What this config actually points at: the remote host or the container image.
// Two configs of the same backend are told apart by it.
function targetSummary(record: SandboxConfigRecord): string {
  if (record.sandbox_type === 'docker') {
    return record.config?.docker?.image || ''
  }
  return endpointHost(record)
}

interface CardWarning {
  key: string
  text: string
}

const REMOTE_BACKENDS = new Set(['cube', 'e2b'])

// Cards only surface blockers: healthy defaults (template present, timeout,
// TTL, env count) belong in the editor, not on every tile. Nothing here
// probes a provider; liveness stays behind the card menu.
const cardWarnings = computed<Record<string, CardWarning[]>>(() => {
  const map: Record<string, CardWarning[]> = {}
  for (const record of records.value) {
    map[record.id] = buildCardWarnings(record)
  }
  return map
})

function buildCardWarnings(record: SandboxConfigRecord): CardWarning[] {
  const warnings: CardWarning[] = []
  const config = record.config || {}
  const remote = config.cube || config.e2b

  if (REMOTE_BACKENDS.has(record.sandbox_type)) {
    if (!remote?.template_id?.trim()) {
      warnings.push({
        key: 'template',
        text: t('settings.sandbox.templateNotConfigured'),
      })
    }
    // Cube API keys are optional; only E2B fails at runtime without one.
    if (record.sandbox_type === 'e2b' && !remote?.api_key?.trim()) {
      warnings.push({
        key: 'credential',
        text: t('settings.sandbox.cardCredentialMissing'),
      })
    }
  }
  if (record.sandbox_type === 'docker' && !dockerBackendEnabled.value) {
    warnings.push({
      key: 'docker-disabled',
      text: t('settings.sandbox.dockerDisabledCard'),
    })
  }
  if (record.sandbox_type === 'docker' && !config.docker?.image?.trim()) {
    warnings.push({
      key: 'image',
      text: t('settings.sandbox.imageNotConfigured'),
    })
  }
  return warnings
}

async function load() {
  loading.value = true
  try {
    const res = await listSandboxConfigs()
    records.value = res?.data || []
    workspaceScriptsDisabled.value = res?.workspace_scripts_disabled === true
  } catch (e: any) {
    toast.error(e?.message || t('settings.sandbox.loadFailed'))
  } finally {
    loading.value = false
  }
}

// Switch on = scripts allowed. Turning it off asks first; turning it back on does not.
async function onScriptsSwitch(allowed: boolean) {
  if (policySaving.value) return
  if (allowed) {
    await setScriptsDisabled(false)
    return
  }
  const ok = await confirmDialog({
    title: t('settings.sandbox.disableScriptsConfirm'),
    confirmText: t('settings.sandbox.disableScripts'),
    cancelText: t('common.cancel'),
    destructive: true,
  })
  if (ok) await setScriptsDisabled(true)
}

async function setScriptsDisabled(disabled: boolean) {
  policySaving.value = true
  try {
    const res = await setSandboxWorkspacePolicy(disabled)
    workspaceScriptsDisabled.value = res?.workspace_scripts_disabled === true
    toast.success(
      disabled ? t('settings.sandbox.scriptsDisabled') : t('settings.sandbox.scriptsEnabled'),
    )
  } catch (e: any) {
    toast.error(e?.message || t('settings.sandbox.policySaveFailed'))
  } finally {
    policySaving.value = false
  }
}

async function onMenuAction(action: string, record: SandboxConfigRecord) {
  if (action === 'edit') {
    openEdit(record)
    return
  }
  if (action === 'inventory') {
    await openInventory(record)
    return
  }
  if (action === 'delete') {
    void confirmRemove(record)
  }
}

async function confirmRemove(record: SandboxConfigRecord) {
  await onDeleteConfirmOpen(true, record)
  confirmDelete({
    body: deleteConfirmText(record),
    onConfirm: () => removeRecord(record),
  })
}

async function openInventory(record: SandboxConfigRecord) {
  inventoryRecord.value = record
  inventoryNotice.value = ''
  showInventory.value = true
  inventoryLoading.value = true
  inventory.value = null
  sessionTitles.value = {}
  userSandboxes.value = []
  releaseDialogVisible.value = false
  releaseTarget.value = null
  try {
    const res = await getSandboxConfigInventory(record.id)
    inventory.value = res?.data || null
    await Promise.all([
      loadSessionTitles(inventory.value?.session_ids || []),
      loadUserSandboxes(record.id),
    ])
  } catch (e: any) {
    toast.error(e?.message || t('settings.sandbox.inventoryFailed'))
    showInventory.value = false
  } finally {
    inventoryLoading.value = false
  }
}

async function removeRecord(record: SandboxConfigRecord, force = false) {
  try {
    await deleteSandboxConfig(record.id, force)
    toast.success(t('settings.sandbox.deleted'))
    showInventory.value = false
    await load()
  } catch (e: any) {
    const refusal = parseSandboxConflict(e)
    // Both refusals are about what the config still occupies, so both land in
    // the occupancy drawer where that state is spelled out. Counted sandboxes
    // are never overridable — forcing the row away would leave paused instances
    // nobody can reach, billing indefinitely — so only the unverifiable case
    // offers a force option there.
    if (refusal?.code === 'sandboxes_still_live') {
      showRefusal(record, 'blocked', refusal.inventory)
      return
    }
    if (refusal?.code === 'sandbox_inventory_unverifiable') {
      showRefusal(record, 'unverifiable', refusal.inventory)
      return
    }
    toast.error(e?.message || t('settings.sandbox.deleteFailed'))
  }
}

function showRefusal(
  record: SandboxConfigRecord,
  notice: 'blocked' | 'unverifiable',
  inv?: SandboxInventory,
) {
  inventoryRecord.value = record
  inventoryNotice.value = notice
  inventory.value = inv || { sandbox_count: 0, unverifiable: notice === 'unverifiable' }
  inventoryLoading.value = false
  showInventory.value = true
  userSandboxes.value = []
  releaseDialogVisible.value = false
  releaseTarget.value = null
  void loadSessionTitles(inventory.value.session_ids || [])
  void loadUserSandboxes(record.id)
}

async function forceRemove(record: SandboxConfigRecord) {
  await removeRecord(record, true)
}

onMounted(async () => {
  await deploymentCapabilities.ensureLoaded()
  load()
})
</script>

<style lang="less" scoped>
@import (reference) '@/components/css/settings-section.less';
@import (reference) '@/components/css/provider-card.less';

.sandbox-settings { .settings-list-page(); container-type: inline-size; }
.section-header { .settings-section-header(); flex-shrink: 0; margin-bottom: 20px; }
.section-header__main { min-width: 0; }
.section-header__top { margin-bottom: 8px; padding-right: 28px; }
.section-header__titlewrap {
  display: flex; align-items: center; gap: 6px;
  h2 { margin-bottom: 0; }
}
.header-actions { display: flex; align-items: center; gap: 12px; flex-shrink: 0; }
.header-action { .settings-list-action(); }
.hint-popover__link {
  display: inline-flex; align-items: center; align-self: flex-start; gap: 5px; margin-top: 4px;
  color: var(--primary); font-size: var(--app-text-sm); text-decoration: none;
  &:hover { text-decoration: underline; }
}
.hint-trigger { .settings-title-help(); }
.hint-popover { display: flex; flex-direction: column; gap: 4px; max-width: 340px; }
.hint-popover__title { margin: 0; color: var(--foreground); font-size: var(--app-text-md); font-weight: 600; }
.hint-popover__text { margin: 0; color: var(--muted-foreground); font-size: var(--app-text-sm); line-height: 1.55; }
.setting-row {
  display: flex; align-items: center; justify-content: space-between; gap: 24px;
  flex-shrink: 0; padding: 14px 16px; margin-bottom: 16px;
  border: 1px solid var(--border); border-radius: var(--app-radius-lg);
  background: var(--card);
}
.setting-info {
  .setting-info(); max-width: none;
  label { font-size: var(--app-text-md); }
  .desc { font-size: var(--app-text-sm); }
}
.setting-control { display: flex; align-items: center; flex-shrink: 0; }
.sandbox-tabs-row {
  display: flex; align-items: center; gap: 20px; flex-shrink: 0;
  border-bottom: 1px solid var(--border);
}
.sandbox-type-tabs {
  :deep([data-slot=tabs-trigger]) { font-size: var(--app-text-base); }
  :deep([data-slot=tabs-trigger][data-state=active]) {
    .sandbox-tab-icon { color: var(--primary); }
    .sandbox-tab-count { color: var(--primary); background: color-mix(in srgb, var(--primary) 12%, transparent); }
  }
}
.sandbox-tab-label {
  display: inline-flex; align-items: center; gap: 6px;
  :deep(.sandbox-badge) { background: transparent; }
}
.sandbox-tab-count {
  min-width: 20px; height: 20px; padding: 0 6px; box-sizing: border-box;
  border-radius: var(--app-radius-pill); background: var(--muted);
  color: var(--muted-foreground); font-size: var(--app-text-xs); line-height: 20px;
  text-align: center; font-variant-numeric: tabular-nums;
}
.sandbox-search {
  flex: 0 0 240px;
  width: 240px;
}
.sandbox-list-scroll { flex: 1; min-height: 0; overflow: auto; padding: 16px 0 28px; }
.sandbox-list-loading { display: block; min-height: 160px; }
.sandbox-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr));
  gap: 12px;
}
.sandbox-card {
  .provider-card();
  &--clickable { .provider-card-interactive(); }
}
.sandbox-empty { padding: 40px 16px; }
.sandbox-card__body {
  .provider-card-body();
}

.sandbox-card__header {
  .provider-card-header();
}

.sandbox-card__title {
  .provider-card-title();
}

.sandbox-card__subtitle {
  .provider-card-subtitle();
}

.sandbox-card__type {
  font-weight: 500;
}

.sandbox-card__sep {
  color: color-mix(in srgb, var(--muted-foreground) 75%, transparent);
}

.sandbox-card__desc {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.sandbox-card__url {
  font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
  font-size: var(--app-text-xs);
  line-height: 1.4;
  color: color-mix(in srgb, var(--muted-foreground) 75%, transparent);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
}

.sandbox-card__warnings {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 8px;
  margin: 2px 0 0;
  padding: 0;
  list-style: none;

  li {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    color: var(--warning);
    font-size: var(--app-text-sm);
    line-height: 1.4;
  }
}

.sandbox-card__actions {
  flex-shrink: 0;
}

.sandbox-card__more {
  .provider-card-more();
}

.sandbox-card:hover .sandbox-card__more,
.sandbox-card:focus-within .sandbox-card__more,
.sandbox-card__actions:focus-within .sandbox-card__more {
  opacity: 1;
}

.sandbox-docker-banner { margin-bottom: 12px; }
.sandbox-docker-disabled { padding: 48px 16px 24px; text-align: center; }
.sandbox-empty-hint { margin: 8px 0 0; font-size: var(--app-text-md); color: color-mix(in srgb, var(--muted-foreground) 75%, transparent); }
@container (max-width: 760px) {
  .section-header__top { align-items: flex-start; flex-wrap: wrap; gap: 12px; }
  .sandbox-tabs-row { flex-wrap: wrap; gap: 0; }
  .sandbox-type-tabs { flex-basis: 100%; }
  .sandbox-search { flex: 1 1 100%; width: 100%; margin: 8px 0; }
}

.inventory-banner {
  margin-bottom: 4px;
}

.inventory-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.inventory-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  margin: 0;
  padding: 6px 8px;
  border: 0;
  border-radius: var(--app-radius-sm);
  background: transparent;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;

  &:hover,
  &:focus-visible {
    background: var(--accent);
  }

  &:focus-visible {
    outline: 2px solid var(--ring);
    outline-offset: 2px;
  }
}

.inventory-row__text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.inventory-row__title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--foreground);
  font-size: var(--app-text-md);
  line-height: 1.4;
}

.inventory-row__meta {
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
  line-height: 1.4;
}

.inventory-row__chevron {
  flex-shrink: 0;
  color: color-mix(in srgb, var(--muted-foreground) 75%, transparent);
}

.inventory-empty,
.inventory-agents {
  margin: 0;
  color: var(--muted-foreground);
  font-size: var(--app-text-md);
  line-height: 1.5;
}

.section-help {
  margin: 8px 0 0;
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
  line-height: 1.5;
}

.user-sandbox-table {
  overflow-x: auto;
}

.user-sandbox-release-confirm {
  margin: 0;
  line-height: 1.5;
}
</style>

<style lang="less">
.setting-drawer .inventory-section.setting-drawer__section {
  padding: 0;
  gap: 8px;
  border-bottom: none;
  animation: none;
}
</style>
