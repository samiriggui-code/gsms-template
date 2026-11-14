<template>
  <div class="pk-page gs-ui flex h-full min-h-0 min-w-0 flex-1">
    <div class="pk-page-content flex h-full min-h-0 min-w-0 flex-1 flex-col px-7 pt-5 max-[720px]:overflow-x-hidden max-[720px]:overflow-y-auto max-[720px]:px-4 max-[720px]:pt-4">
      <PkPageHeader :title="title" :icon="icon" :subtitle="subtitle" :back="back" :back-label="backLabel">
        <template v-if="$slots.actions" #actions><slot name="actions" /></template>
      </PkPageHeader>
      <div v-if="$slots.toolbar" class="pk-toolbar flex shrink-0 flex-wrap items-center gap-3 pb-3"><slot name="toolbar" /></div>
      <div ref="mainEl" class="pk-page-main flex min-h-0 min-w-0 flex-1 flex-col overflow-x-hidden overflow-y-auto pt-1 pb-6 *:shrink-0 max-[720px]:flex-none max-[720px]:overflow-visible">
        <slot name="before" />
        <div v-if="loading && !items" class="pk-cards" aria-busy="true">
          <Card v-for="n in 6" :key="n" class="gap-2 p-4 shadow-xs">
            <Skeleton class="h-4 w-1/2" /><Skeleton class="h-4 w-full" /><Skeleton class="h-4 w-[70%]" />
          </Card>
        </div>
        <PkRefusal v-else-if="error" :error="error">
          <Button size="sm" variant="outline" @click="emit('retry')">{{ t('pageKit.commun.reessayer') }}</Button>
        </PkRefusal>
        <template v-else-if="items">
          <PkEmptyState v-if="!items.length" :title="emptyTitle || t('pageKit.commun.aucunResultat')" :description="emptyDescription">
            <slot name="empty-actions" />
          </PkEmptyState>
          <component :is="useTable ? Card : 'div'" v-else :class="useTable ? 'list-card gap-0 overflow-hidden py-0 shadow-xs' : 'list-plain'">
            <div class="table-bar flex flex-wrap items-center justify-between gap-x-3 gap-y-2" :class="useTable ? 'border-b px-4 py-3' : 'mb-2.5'">
              <span class="text-sm tabular-nums text-muted-foreground" aria-live="polite">
                {{ t('pageKit.liste.lignes', { n: items.length }, items.length) }}
                <span v-if="sort.sortBy" class="opacity-70">· {{ t('pageKit.liste.trieesSur', { col: sortedTitle }) }}</span>
              </span>
              <div class="flex flex-wrap items-center gap-2">
                <ToggleGroup v-if="canSwitchView" :model-value="view" type="single" variant="outline" size="sm"
                  :aria-label="t('pageKit.liste.affichage')" @update:model-value="(v) => v && (view = v as 'table' | 'cards')">
                  <ToggleGroupItem value="table" :aria-label="t('pageKit.liste.vueListe')" :title="t('pageKit.liste.vueListe')"><AppIcon name="view-list" /></ToggleGroupItem>
                  <ToggleGroupItem value="cards" :aria-label="t('pageKit.liste.vueCartes')" :title="t('pageKit.liste.vueCartes')"><AppIcon name="view-module" /></ToggleGroupItem>
                </ToggleGroup>
                <template v-if="useTable">
                  <ToggleGroup :model-value="density" type="single" variant="outline" size="sm"
                    :aria-label="t('pageKit.liste.densite')" @update:model-value="(v) => v && (density = v as typeof density)">
                    <ToggleGroupItem value="compact" :aria-label="t('pageKit.liste.compacte')" :title="t('pageKit.liste.compacte')">
                      <AppIcon name="format-vertical-align-center" />
                    </ToggleGroupItem>
                    <ToggleGroupItem value="confort" :aria-label="t('pageKit.liste.confortable')" :title="t('pageKit.liste.confortable')">
                      <AppIcon name="line-height" />
                    </ToggleGroupItem>
                  </ToggleGroup>
                  <Popover>
                    <PopoverTrigger as-child>
                      <Button size="sm" variant="outline" :aria-label="t('pageKit.liste.colonnes')">
                        <AppIcon name="setting-1" />{{ isNarrow ? '' : t('pageKit.liste.colonnes') }}
                      </Button>
                    </PopoverTrigger>
                    <PopoverContent align="end" class="gs-ui w-auto px-3 py-2.5">
                      <fieldset class="m-0 flex max-h-80 min-w-[200px] flex-col gap-1.5 overflow-y-auto border-0 p-0">
                        <legend class="mb-1.5 p-0 text-xs font-semibold text-muted-foreground">{{ t('pageKit.liste.colonnesVisibles') }}</legend>
                        <Label v-for="(c, i) in columns" :key="c.colKey" class="flex items-center gap-2 py-1 font-normal">
                          <Checkbox :model-value="!hidden.has(c.colKey)" :disabled="i === 0"
                            @update:model-value="(v) => toggleColumn(c.colKey, v === true)" />{{ c.title }}
                        </Label>
                        <Button v-if="hidden.size" variant="link" size="sm" class="h-auto justify-start p-0" @click="resetColumns">{{ t('pageKit.liste.toutAfficher') }}</Button>
                      </fieldset>
                    </PopoverContent>
                  </Popover>
                </template>
                <Button v-if="exportable && columns.length" size="sm" variant="outline" :title="t('pageKit.liste.exporterAide')"
                  @click="exportCsv">
                  <AppIcon name="download" />{{ t('pageKit.liste.exporter') }}
                </Button>
              </div>
            </div>
            <!-- eslint-disable-next-line vuejs-accessibility/no-static-element-interactions -->
            <div v-if="useTable" class="table-wrap" @keydown.enter="rowKeydown">
              <Table class="pk-list-table" :class="{ 'is-clickable': !!rowTo, 'is-compact': density === 'compact' }">
                <TableHeader class="sticky top-0 z-[1] bg-muted/60 backdrop-blur-sm">
                  <TableRow>
                    <TableHead v-for="col in tableColumns" :key="col.colKey"
                      :style="{ width: col.width ? `${parseInt(String(col.width), 10)}px` : undefined, minWidth: `${col.minWidth}px` }"
                      :class="{ 'text-right': col.align === 'right', 'text-center': col.align === 'center' }"
                      :aria-sort="sort.sortBy === col.colKey ? (sort.descending ? 'descending' : 'ascending') : undefined">
                      <Button v-if="col.sorter" type="button" variant="ghost" size="xs"
                        class="-mx-1.5 h-auto gap-1 px-1.5 py-0.5 font-medium text-inherit hover:bg-transparent hover:text-foreground has-[>svg]:px-1.5"
                        @click="cycleSort(col.colKey)">
                        {{ col.title }}
                        <ArrowUpIcon v-if="sort.sortBy === col.colKey && !sort.descending" class="size-3.5" />
                        <ArrowDownIcon v-else-if="sort.sortBy === col.colKey" class="size-3.5" />
                        <ArrowUpDownIcon v-else class="size-3.5 opacity-40" />
                      </Button>
                      <template v-else>{{ col.title }}</template>
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow v-for="row in pageItems" :key="String(row[rowKey])" v-bind="rowAttributes({ row })"
                    :class="rowClass({ row })" @click="rowClick({ row })">
                <TableCell v-for="col in visibleColumns" :key="col.colKey"
                  :class="{ 'text-right': (col.align ?? (col.kind === 'centimes' || col.kind === 'euros' ? 'right' : undefined)) === 'right', 'text-center': col.align === 'center' }">
                  <slot :name="`cell-${col.colKey}`" :row="row as T">
                    <component :is="col.link && rowTo ? RouterLink : 'span'" v-bind="col.link && rowTo ? { to: rowTo(row as T), class: 'cell-link font-medium text-foreground no-underline hover:text-primary', onClick: stop } : { class: 'cell-plain' }">
                      <span v-if="col.kind === 'person'" class="inline-flex min-w-0 items-center gap-2">
                        <PkPersonAvatar :name="raw(row, col.colKey)" :photo="col.photoKey ? row[col.photoKey] : null" :size="density === 'compact' ? 24 : 30" />
                        <span class="flex min-w-0 flex-col">
                          <span class="truncate font-medium">{{ display(row, col.colKey) }}</span>
                          <span v-if="col.emailKey && row[col.emailKey]" class="text-xs font-normal text-muted-foreground [overflow-wrap:break-word]">{{ row[col.emailKey] }}</span>
                        </span>
                      </span>
                      <PkStatusTag v-else-if="col.kind === 'status'" :code="raw(row, col.colKey)" :label="col.labelKey ? row[col.labelKey] : null" />
                      <span v-else-if="col.kind === 'centimes' || col.kind === 'euros'" class="inline-block whitespace-nowrap tabular-nums">{{ cellText(row, col) }}</span>
                      <time v-else-if="col.kind === 'relative'" :datetime="raw(row, col.colKey) ?? undefined" :title="exactDate(raw(row, col.colKey))">{{ fmtRelative(raw(row, col.colKey)) }}</time>
                      <template v-else>{{ cellText(row, col) }}</template>
                    </component>
                  </slot>
                </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
            <div v-else class="pk-cards">
              <template v-for="item in pageItems" :key="String(item[rowKey])">
                <slot name="card" :item="item" />
              </template>
            </div>
            <div class="pager flex flex-wrap items-center justify-between gap-2 max-[720px]:justify-center" :class="useTable ? 'border-t px-4 py-2.5' : 'mt-3'">
              <span class="text-sm tabular-nums text-muted-foreground">{{ t('pageKit.liste.plage', { from: rangeFrom, to: rangeTo, total: sortedItems.length }) }}</span>
              <GsPagination v-model:page="page" :total="sortedItems.length" :page-size="pageSize" />
            </div>
          </component>
        </template>
        <slot name="after" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts" generic="T extends Record<string, any>">
/**
 * Patron de niveau 2 (liste) : en-tête + action, barre de filtres, tableau (≥ 768 px) ou cartes (téléphone),
 * pagination, squelette, état vide illustré et refus lisible. La page fournit les lignes déjà filtrées par l'API.
 * Ici, uniquement de la présentation : tri des lignes reçues (aucune route ne propose de tri), colonnes visibles et
 * densité mémorisées par utilisateur, export CSV des lignes reçues telles qu'affichées (aucun calcul).
 */
import { computed, reactive, ref, useSlots, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowDownIcon, ArrowUpDownIcon, ArrowUpIcon } from '@lucide/vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import GsPagination from '@/components/gs/GsPagination.vue'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import PkPageHeader from './PkPageHeader.vue'
import PkRefusal from './PkRefusal.vue'
import PkEmptyState from './PkEmptyState.vue'
import PkPersonAvatar from './PkPersonAvatar.vue'
import PkStatusTag from './PkStatusTag.vue'
import { useIsMobile } from './useIsMobile'
import { loadPreference, savePreference } from '@/composables/preferenceStorage'
import { fmtDate, fmtDateTime, stateLabel } from './format'
import { exactDate, fmtCentimes, fmtEuros, fmtRelative, toCsv } from './cellFormat'

export interface ListColumn {
  colKey: string
  title: string
  width?: number | string
  /** Cellule cliquable vers la fiche (`rowTo`). */
  link?: boolean
  /**
   * Rendu riche sans gabarit de la page : personne (photo `photoKey` ou initiales + nom + e-mail `emailKey`), statut (`labelKey`),
   * montant en centimes ou en euros (aligné à droite), date, date et heure, date relative (date exacte au survol).
   */
  kind?: 'text' | 'person' | 'status' | 'centimes' | 'euros' | 'date' | 'datetime' | 'relative'
  emailKey?: string
  photoKey?: string
  labelKey?: string
  align?: 'left' | 'right' | 'center'
  minWidth?: number
  /** Tri des lignes reçues ; vrai par défaut si la valeur est simple (texte, nombre, date). */
  sortable?: boolean
  /** Texte de la cellule pour le tri et l'export quand la page la dessine elle-même (objet, gabarit). */
  text?: (row: any) => string | number | null | undefined
}

const props = withDefaults(defineProps<{
  title: string
  icon?: string
  subtitle?: string
  back?: string
  backLabel?: string
  items: T[] | null
  loading?: boolean
  error?: unknown
  /** Colonnes du tableau (grand écran) ; sans colonnes, la liste reste en cartes. */
  columns?: ListColumn[]
  rowKey?: string
  rowTo?: (row: T) => string
  emptyTitle?: string
  emptyDescription?: string
  pageSize?: number
  /** Clé de mémorisation des colonnes visibles (par défaut : le nom de la route). */
  storageKey?: string
  exportable?: boolean
}>(), {
  icon: 'app', subtitle: '', back: '', backLabel: '', loading: false, columns: () => [], rowKey: 'id',
  rowTo: undefined, emptyTitle: '', emptyDescription: '', pageSize: 24, storageKey: '', exportable: true,
})
const emit = defineEmits<{ retry: [] }>()
const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const isMobile = useIsMobile()
const mainEl = ref<HTMLElement | null>(null)
const isNarrow = computed(() => isMobile.value)
const stop = (e: Event) => e.stopPropagation()

// ── Préférences d'affichage (par utilisateur, stockage local protégé) ─────────────────────────────────────
const prefKey = computed(() => `pageKit.liste.${props.storageKey || String(route.name ?? route.path)}`)
function readHidden(): Set<string> {
  try {
    const v = JSON.parse(loadPreference(`${prefKey.value}.colonnes`) ?? '[]')
    return new Set(Array.isArray(v) ? v.filter((x) => typeof x === 'string') : [])
  } catch {
    return new Set()
  }
}
const hidden = ref<Set<string>>(readHidden())
watch(prefKey, () => { hidden.value = readHidden() })
function saveHidden() { savePreference(`${prefKey.value}.colonnes`, JSON.stringify([...hidden.value])) }
function toggleColumn(key: string, visible: boolean) {
  const next = new Set(hidden.value)
  if (visible) next.delete(key)
  else next.add(key)
  hidden.value = next
  saveHidden()
}
function resetColumns() { hidden.value = new Set(); saveHidden() }

const density = ref<'compact' | 'confort'>(loadPreference('pageKit.liste.densite') === 'compact' ? 'compact' : 'confort')
watch(density, (v) => savePreference('pageKit.liste.densite', v))

// ── Valeurs affichées, tri et export ──────────────────────────────────────────────────────────────────────
const raw = (row: Record<string, any>, key: string) => row[key]
const display = (row: Record<string, any>, key: string) => {
  const v = row[key]
  return v === null || v === undefined || v === '' ? '—' : String(v)
}
function cellText(row: Record<string, any>, col: ListColumn): string {
  if (col.text) {
    const v = col.text(row)
    return v === null || v === undefined || v === '' ? '—' : String(v)
  }
  const v = row[col.colKey]
  switch (col.kind) {
    case 'centimes': return fmtCentimes(v)
    case 'euros': return fmtEuros(v)
    case 'date': return fmtDate(v)
    case 'datetime': return fmtDateTime(v)
    case 'relative': return exactDate(v) || '—'
    case 'status': return (col.labelKey && row[col.labelKey]) || stateLabel(v)
    default:
      if (v !== null && typeof v === 'object') return '—'
      return display(row, col.colKey)
  }
}
function sortValue(row: Record<string, any>, col: ListColumn): string | number | null {
  const v = col.text ? col.text(row) : row[col.colKey]
  if (v === null || v === undefined || v === '') return null
  if (typeof v === 'number') return v
  if (typeof v === 'boolean') return v ? 1 : 0
  if (typeof v === 'object') return null
  if (col.kind === 'centimes' || col.kind === 'euros') { const n = Number(v); return Number.isFinite(n) ? n : String(v) }
  if (col.kind === 'status') return cellText(row, col)
  return String(v)
}
const isSortable = (col: ListColumn) => {
  if (col.sortable !== undefined) return col.sortable
  if (col.text) return true
  const sample = (props.items ?? []).find((r) => r[col.colKey] !== null && r[col.colKey] !== undefined)?.[col.colKey]
  return sample === undefined || typeof sample !== 'object'
}

const sort = reactive<{ sortBy: string; descending: boolean }>({ sortBy: '', descending: false })
const onSort = (s: { sortBy: string; descending: boolean } | undefined) => {
  sort.sortBy = s?.sortBy ?? ''
  sort.descending = !!s?.descending
  page.value = 1
}
// En-tête cliquable : croissant, puis décroissant, puis sans tri (comme le tableau TDesign).
function cycleSort(colKey: string) {
  if (sort.sortBy !== colKey) onSort({ sortBy: colKey, descending: false })
  else if (!sort.descending) onSort({ sortBy: colKey, descending: true })
  else onSort(undefined)
}
const sortedTitle = computed(() => props.columns.find((c) => c.colKey === sort.sortBy)?.title ?? '')
const collator = computed(() => new Intl.Collator(locale.value, { numeric: true, sensitivity: 'base' }))
const sortedItems = computed<T[]>(() => {
  const list = props.items ?? []
  const col = props.columns.find((c) => c.colKey === sort.sortBy)
  if (!col) return list
  const dir = sort.descending ? -1 : 1
  return [...list].sort((a, b) => {
    const va = sortValue(a, col)
    const vb = sortValue(b, col)
    if (va === null) return vb === null ? 0 : 1 // valeurs vides toujours en fin
    if (vb === null) return -1
    if (typeof va === 'number' && typeof vb === 'number') return (va - vb) * dir
    return collator.value.compare(String(va), String(vb)) * dir
  })
})

const page = ref(1)
watch(() => props.items, () => { page.value = 1 })
const pageItems = computed(() => sortedItems.value.slice((page.value - 1) * props.pageSize, page.value * props.pageSize))
const rangeFrom = computed(() => (sortedItems.value.length ? (page.value - 1) * props.pageSize + 1 : 0))
const rangeTo = computed(() => Math.min(page.value * props.pageSize, sortedItems.value.length))
// Affichage « Liste » (tableau) ou « Cartes » au choix, mémorisé par page ; sur téléphone, toujours les cartes.
const slots = useSlots()
const canSwitchView = computed(() => props.columns.length > 0 && !!slots.card && !isMobile.value)
const view = ref<'table' | 'cards'>('table')
const readView = () => { view.value = loadPreference(`${prefKey.value}.affichage`) === 'cards' ? 'cards' : 'table' }
readView()
watch(prefKey, readView)
watch(view, (v) => savePreference(`${prefKey.value}.affichage`, v))
const useTable = computed(() => props.columns.length > 0 && !isMobile.value && (view.value === 'table' || !slots.card))
const visibleColumns = computed(() => props.columns.filter((c, i) => i === 0 || !hidden.value.has(c.colKey)))
const tableColumns = computed(() => visibleColumns.value.map((c) => ({
  colKey: c.colKey, title: c.title, width: c.width,
  // Largeur minimale : un nom ou un intitulé ne se coupe jamais au milieu d'un mot faute de place.
  minWidth: c.minWidth ?? (c.kind === 'person' ? 200 : 110),
  align: c.align ?? (c.kind === 'centimes' || c.kind === 'euros' ? 'right' : undefined),
  sorter: isSortable(c),
})))

function exportCsv() {
  const cols = useTable.value ? visibleColumns.value : props.columns
  const rows = sortedItems.value.map((r) => cols.map((c) => { const v = cellText(r, c); return v === '—' ? '' : v }))
  const blob = new Blob([toCsv(cols.map((c) => c.title), rows)], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  const slug = props.title.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '')
  a.href = url
  a.download = `${slug || 'liste'}-${new Date().toISOString().slice(0, 10)}.csv`
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

// ── Lignes : survol, ligne ouverte en dernier, clavier ─────────────────────────────────────────────────────
const lastOpened = ref<string>('')
const rowAttributes = ({ row }: { row: Record<string, any> }) =>
  (props.rowTo ? { tabindex: 0, 'data-row-key': String(row[props.rowKey]) } : {})
const rowClass = ({ row }: { row: Record<string, any> }) => (String(row[props.rowKey]) === lastOpened.value ? 'is-last-opened' : '')
function open(row: Record<string, any>) {
  if (!props.rowTo) return
  lastOpened.value = String(row[props.rowKey])
  router.push(props.rowTo(row as T))
}
const rowClick = ({ row }: { row: Record<string, any> }) => open(row)
function rowKeydown(e: KeyboardEvent) {
  const tr = (e.target as HTMLElement | null)?.closest?.('tr[data-row-key]')
  if (!tr || e.target !== tr) return
  const row = pageItems.value.find((r) => String(r[props.rowKey]) === tr.getAttribute('data-row-key'))
  if (row) open(row)
}
</script>

<style scoped>
/* Liste en composants shadcn-vue (Card, Table, ToggleGroup) ; ne restent que les états du tableau. */
.pk-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 270px), 1fr));
  gap: 12px;
}
.table-wrap :deep(.is-compact td),
.table-wrap :deep(.is-compact th) { padding-top: 4px; padding-bottom: 4px; }
.table-wrap :deep(.is-clickable tbody tr) { cursor: pointer; }
.table-wrap :deep(tbody td) { vertical-align: middle; }
.table-wrap :deep(tbody tr:focus-visible) { outline: 2px solid var(--ring); outline-offset: -2px; }
.table-wrap :deep(tbody tr.is-last-opened) { box-shadow: inset 3px 0 0 var(--primary); background: var(--accent); }
time { white-space: nowrap; text-decoration: underline dotted var(--muted-foreground); text-underline-offset: 3px; cursor: help; }
</style>
