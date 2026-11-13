<template>
  <PkListPage :title="t('conversations.titre')" icon="chat" :subtitle="subtitle" :items="rows" :loading="loading" :error="error"
    :columns="columns" :row-to="openPath" :page-size="1000" :exportable="false"
    :empty-title="filtered ? t('pageKit.commun.aucunResultat') : t('conversations.aucune')"
    :empty-description="filtered ? t('pageKit.commun.aucunResultatFiltres') : t('conversations.aucuneAide')" @retry="load">
    <template #toolbar>
      <GsSelect v-model="assistant" class="filter" :options="assistantOptions" :aria-label="t('conversations.filtrerAssistant')" />
      <GsSelect v-model="period" class="filter" :options="periodOptions" :aria-label="t('conversations.filtrerDate')" />
      <GsSearchInput v-model="query" class="search" :placeholder="t('conversations.rechercher')" :aria-label="t('conversations.rechercher')" />
      <!-- Dans la barre d'outils, qui ne défile pas : l'action reste visible quand on coche loin dans la liste. -->
      <div v-if="selected.length" class="selection-bar">
        <span class="selection-bar__count" aria-live="polite">{{ t('conversations.nSelectionnees', { n: selected.length }, selected.length) }}</span>
        <Button variant="outline" size="sm" @click="confirmDelete" class="selection-bar__delete text-destructive hover:text-destructive"><AppIcon name="delete" />
          {{ t('pageKit.commun.supprimer') }}
        </Button>
      </div>
    </template>

    <template v-if="rows?.length" #before>
      <div class="select-all">
        <Label class="flex items-center gap-2 font-normal"><Checkbox :model-value="(someSelected) ? 'indeterminate' : (allSelected)" @update:model-value="(v) => toggleAll(v === true)" />{{ t('conversations.toutSelectionner') }}</Label>
      </div>
    </template>

    <template #cell-select="{ row }">
      <span @click.stop><Checkbox :model-value="isSelected(row.id)" :aria-label="t('conversations.selectionner')" @update:model-value="toggle(row.id)" /></span>
    </template>
    <template #cell-title="{ row }">
      <router-link :to="openPath(row)" class="cell-title" @click.stop>
        <AppIcon v-if="row.is_pinned" name="pin-filled" :size="14" class="pin" :aria-label="t('conversations.epinglee')" />{{ titleOf(row) }}
      </router-link>
    </template>
    <template #cell-assistant="{ row }">{{ assistantOf(row) || '—' }}</template>
    <template #cell-actions="{ row }">
      <div class="row-actions" @click.stop>
        <button type="button" class="link-btn" @click="openRename(row)">{{ t('conversations.renommer') }}</button>
        <button type="button" class="link-btn" :disabled="pinning === row.id" @click="togglePin(row)">{{ row.is_pinned ? t('conversations.desepingler') : t('conversations.epingler') }}</button>
      </div>
    </template>

    <template #card="{ item }">
      <article class="card">
        <div class="card-header">
          <div class="card-header-left conv-head">
            <Checkbox :model-value="isSelected(item.id)" :aria-label="t('conversations.selectionner')" @update:model-value="toggle(item.id)" />
            <router-link :to="openPath(item)" class="card-title conv-title" :title="titleOf(item)">{{ titleOf(item) }}</router-link>
            <AppIcon v-if="item.is_pinned" name="pin-filled" :size="14" class="pin" :aria-label="t('conversations.epinglee')" />
          </div>
        </div>
        <div class="card-bottom">
          <div class="card-meta">
            <span v-if="assistantOf(item)"><AppIcon name="user-circle" :size="14" />{{ assistantOf(item) }}</span>
            <span><AppIcon name="time" :size="14" /><time :datetime="item.updated_at" :title="exactDate(item.updated_at)">{{ fmtRelative(item.updated_at) }}</time></span>
          </div>
          <div class="row-actions card-actions">
            <router-link :to="openPath(item)" class="link-btn">{{ t('conversations.ouvrir') }}</router-link>
            <button type="button" class="link-btn" @click="openRename(item)">{{ t('conversations.renommer') }}</button>
            <button type="button" class="link-btn" :disabled="pinning === item.id" @click="togglePin(item)">{{ item.is_pinned ? t('conversations.desepingler') : t('conversations.epingler') }}</button>
          </div>
        </div>
      </article>
    </template>

    <template v-if="hasMore" #after>
      <div class="load-more">
        <Button variant="outline" size="sm" :disabled="loadingMore" @click="loadMore"><Spinner v-if="loadingMore" />{{ t('pageKit.commun.chargerSuite') }}</Button>
      </div>
    </template>
  </PkListPage>

  <ActionDialog v-model:visible="rename.visible" :title="t('conversations.renommer')" icon="edit-1" :fields="renameFields"
    width="min(480px, calc(100vw - 32px))" :run="saveRename" @done="renamed" />
</template>

<script setup lang="ts">
import GsSearchInput from '@/components/gs/GsSearchInput.vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import GsSelect from '@/components/gs/GsSelect.vue'
import { Label } from '@/components/ui/label'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
/**
 * Toutes les conversations de l'utilisateur : la barre latérale n'en montre que les plus récentes. Recherche et filtres
 * sont exécutés par l'API sur l'ensemble, jamais sur les seules lignes chargées. Aucune suppression automatique ici :
 * seule la sélection confirmée par l'utilisateur supprime.
 */
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { batchDelSessions, getSessionsList } from '@/api/chat'
import { listAgents } from '@/api/agent'
import { notifySessionMutation, renameSession, setSessionPinned } from '@/components/sessionMutations'
import ActionDialog from '@/components/page-kit/ActionDialog.vue'
import PkListPage, { type ListColumn } from '@/components/page-kit/PkListPage.vue'
import { exactDate, fmtRelative } from '@/components/page-kit/cellFormat'
import { confirmCritical } from '@/components/page-kit/critical'
import {
  CONVERSATION_PAGE_SIZE,
  CONVERSATION_PERIODS,
  conversationListFilters,
  keepSelected,
  type ConversationPeriod,
} from './conversationFilters'

interface ConversationRow {
  id: string
  title?: string
  description?: string
  is_pinned?: boolean
  updated_at?: string
  last_request_state?: { agent_id?: string } | null
}

const { t } = useI18n()

const rows = ref<ConversationRow[] | null>(null)
const total = ref(0)
const page = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
const error = ref<unknown>(null)
const query = ref('')
const assistant = ref('')
const period = ref<ConversationPeriod>('all')
const selected = ref<string[]>([])
const pinning = ref('')
const agents = ref<{ id: string; name: string }[]>([])

// Une réponse devenue obsolète (filtre changé entre-temps) est ignorée.
let requestToken = 0

const filtered = computed(() => Boolean(query.value.trim() || assistant.value || period.value !== 'all'))
const hasMore = computed(() => (rows.value?.length ?? 0) < total.value)
const subtitle = computed(() => t('conversations.sousTitre', { n: total.value }, total.value))

async function fetchPage(target: number) {
  const filters = conversationListFilters({ query: query.value, assistant: assistant.value, period: period.value })
  const res = await getSessionsList(target, CONVERSATION_PAGE_SIZE, undefined, undefined, filters) as any
  if (!res?.success) throw new Error(res?.message || 'list failed')
  return { items: (res.data ?? []) as ConversationRow[], count: Number(res.total ?? 0) }
}

async function load() {
  const token = ++requestToken
  loading.value = true
  error.value = null
  try {
    const { items, count } = await fetchPage(1)
    if (token !== requestToken) return
    rows.value = items
    total.value = count
    page.value = 1
    selected.value = keepSelected(selected.value, items)
  } catch (e) {
    if (token !== requestToken) return
    error.value = e
    rows.value = null
  } finally {
    if (token === requestToken) loading.value = false
  }
}

async function loadMore() {
  if (loadingMore.value || !rows.value) return
  const token = requestToken
  loadingMore.value = true
  try {
    const { items, count } = await fetchPage(page.value + 1)
    if (token !== requestToken || !rows.value) return
    const known = new Set(rows.value.map((r) => r.id))
    rows.value = [...rows.value, ...items.filter((r) => !known.has(r.id))]
    total.value = count
    page.value += 1
  } catch {
    toast.error(t('conversations.chargementEchec'))
  } finally {
    loadingMore.value = false
  }
}

let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(query, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(load, 300)
})
watch([assistant, period], load)
onBeforeUnmount(() => clearTimeout(searchTimer))

onMounted(() => {
  load()
  listAgents().then((res) => { agents.value = (res?.data ?? []).map((a) => ({ id: a.id, name: a.name })) }).catch(() => { agents.value = [] })
})

const assistantOptions = computed(() => [
  { value: '', label: t('conversations.tousAssistants') },
  ...agents.value.map((a) => ({ value: a.id, label: a.name })),
])
const periodOptions = computed(() => CONVERSATION_PERIODS.map((value) => ({ value, label: t(`conversations.periode.${value}`) })))
const columns = computed<ListColumn[]>(() => [
  { colKey: 'select', title: t('conversations.selection'), width: 90, sortable: false },
  { colKey: 'title', title: t('conversations.colTitre'), text: titleOf },
  { colKey: 'assistant', title: t('conversations.colAssistant'), width: 200, text: (r) => assistantOf(r as ConversationRow) },
  { colKey: 'updated_at', title: t('conversations.colActivite'), width: 170, kind: 'relative' },
  { colKey: 'actions', title: '', width: 180, sortable: false },
])

const openPath = (row: ConversationRow) => `/platform/chat/${row.id}`
function titleOf(row: ConversationRow): string { return row.title || t('menu.newSession') }
function assistantOf(row: ConversationRow): string {
  const id = row.last_request_state?.agent_id
  return (id && agents.value.find((a) => a.id === id)?.name) || ''
}

// ── Sélection multiple ──
const isSelected = (id: string) => selected.value.includes(id)
function toggle(id: string) {
  selected.value = isSelected(id) ? selected.value.filter((x) => x !== id) : [...selected.value, id]
}
const allSelected = computed(() => !!rows.value?.length && selected.value.length === rows.value.length)
const someSelected = computed(() => selected.value.length > 0 && !allSelected.value)
function toggleAll(checked: boolean) { selected.value = checked ? (rows.value ?? []).map((r) => r.id) : [] }

// DELETE /sessions/batch avec les seuls identifiants cochés, après confirmation.
async function confirmDelete() {
  const ids = [...selected.value]
  const done = await confirmCritical({
    title: t('conversations.supprimerTitre', { n: ids.length }, ids.length),
    consequence: t('conversations.supprimerConsequence'),
    confirmLabel: t('pageKit.commun.supprimer'),
    run: async () => {
      const res = await batchDelSessions(ids) as any
      if (!res?.success) throw new Error(res?.message || 'delete failed')
      return true
    },
  })
  if (!done) return
  ids.forEach((sessionId) => notifySessionMutation({ sessionId, removed: true }))
  selected.value = []
  toast.success(t('conversations.supprimees', { n: ids.length }, ids.length))
  await load()
}

// ── Renommer, épingler ──
const rename = reactive<{ visible: boolean; row: ConversationRow | null }>({ visible: false, row: null })
const renameFields = computed(() => [{ name: 'title', label: t('conversations.colTitre'), required: true, maxlength: 200, initial: rename.row?.title ?? '' }])
function openRename(row: ConversationRow) { Object.assign(rename, { visible: true, row }) }
const saveRename = (v: Record<string, unknown>) => renameSession(rename.row!.id, String(v.title ?? '').trim(), rename.row!.description ?? '')
async function renamed() {
  toast.success(t('pageKit.commun.enregistre'))
  await load()
}

async function togglePin(row: ConversationRow) {
  pinning.value = row.id
  try {
    await setSessionPinned(row.id, !row.is_pinned)
    await load()
  } catch {
    toast.error(t('conversations.epinglageEchec'))
  } finally {
    pinning.value = ''
  }
}
</script>

<style scoped lang="less">
@import (reference) '@/components/page-kit/page-kit.less';
.search { .pk-search(); }
.filter { width: 200px; @media (max-width: 720px) { width: 100%; } }
.card { .pk-card(); }
.select-all { margin-bottom: 12px; min-height: 24px; }
.selection-bar { flex: 1 1 100%; display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px; }
.selection-bar__count { color: var(--td-text-color-secondary); font-size: var(--app-text-sm); }
.selection-bar__delete { margin-left: auto; }
.conv-head { display: flex; align-items: flex-start; gap: 8px; min-width: 0; }
.conv-title { color: var(--td-text-color-primary); text-decoration: none; &:hover { color: var(--td-brand-color); } }
.cell-title { font-weight: 500; color: var(--td-text-color-primary); text-decoration: none; overflow-wrap: anywhere; &:hover { color: var(--td-brand-color); } }
.pin { color: var(--td-brand-color); margin-right: 4px; flex: none; }
.row-actions { display: flex; flex-wrap: wrap; gap: 4px 12px; }
.card-actions { margin-top: 8px; }
.link-btn { .pk-link-button(); text-decoration: none; }
.load-more { display: flex; justify-content: center; padding: 12px 0 20px; }
</style>
