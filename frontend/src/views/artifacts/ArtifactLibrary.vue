<template>
  <div class="artifact-library gs-ui flex h-full min-h-0 min-w-0 flex-1 flex-col px-7 pt-5 text-foreground max-[720px]:overflow-x-hidden max-[720px]:overflow-y-auto max-[720px]:px-4 max-[720px]:pt-4">
    <header class="mb-4 flex shrink-0 flex-col gap-1" style="--wails-draggable: drag">
      <h1 class="m-0 flex min-w-0 items-center gap-2.5 text-2xl font-semibold tracking-tight text-foreground md:text-3xl" style="--wails-draggable: drag">
        <span class="inline-flex size-9 shrink-0 items-center justify-center rounded-lg border bg-card text-muted-foreground shadow-xs">
          <ResourceIcon type="artifact" :size="18" />
        </span>
        {{ $t('artifactLibrary.title') }}
      </h1>
      <p class="m-0 text-sm text-muted-foreground" style="--wails-draggable: drag">{{ $t('artifactLibrary.subtitle') }}</p>
    </header>

    <div class="toolbar flex shrink-0 flex-wrap items-center justify-between gap-3 border-b pb-3">
      <Tabs :model-value="category" class="max-w-full" @update:model-value="(value) => setCategory(value as ArtifactCategory)">
        <TabsList class="h-auto max-w-full justify-start gap-0.5 overflow-x-auto p-[3px] [scrollbar-width:none]" :aria-label="$t('artifactLibrary.typeFilter')">
          <TabsTrigger v-for="c in ARTIFACT_CATEGORIES" :key="c" :value="c"
            class="h-[26px] flex-none px-3 text-muted-foreground hover:text-foreground data-[state=active]:text-foreground data-[state=active]:shadow-xs">
            {{ $t(`artifactLibrary.categories.${c}`) }}
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <div class="flex max-w-full items-center gap-2 max-[720px]:w-full">
        <ToggleGroup type="single" variant="outline" size="sm" :model-value="viewMode"
          :aria-label="$t('artifactLibrary.viewMode')" class="shrink-0"
          @update:model-value="(value) => value && setViewMode(value as ViewMode)">
          <ToggleGroupItem value="list" :aria-label="$t('artifactLibrary.viewList')" :title="$t('artifactLibrary.viewList')">
            <List />
          </ToggleGroupItem>
          <ToggleGroupItem value="grid" :aria-label="$t('artifactLibrary.viewGrid')" :title="$t('artifactLibrary.viewGrid')">
            <LayoutGrid />
          </ToggleGroupItem>
        </ToggleGroup>
        <GsSearchInput v-model="keyword" class="search-input w-64 max-w-full max-[720px]:w-full max-[720px]:flex-1" :placeholder="$t('artifactLibrary.searchPlaceholder')" />
      </div>
    </div>

    <div ref="scrollRoot" class="library-main flex min-h-0 flex-1 flex-col overflow-x-hidden overflow-y-auto pt-3 pb-6 max-[720px]:flex-none max-[720px]:overflow-visible">
      <!-- « À relire », environnement d'exécution, exemples (views/espace-ia) -->
      <ProductionsGuide />
      <Card v-if="loading && !items.length" class="gap-0 py-1 shadow-xs">
        <div v-for="n in 6" :key="'skel-' + n" class="artifact-row is-skeleton px-4 py-3">
          <div class="grid gap-2"><Skeleton class="h-4 w-2/3" /><Skeleton class="h-3 w-1/3" /></div>
        </div>
      </Card>

      <EmptyState illustration="3"
        v-else-if="loadError && !items.length"
        icon="error-circle"
        :title="$t('artifactLibrary.loadFailed')"
      >
        <Button variant="outline" @click="reload">{{ $t('artifactLibrary.retry') }}</Button>
      </EmptyState>

      <EmptyState illustration="3"
        v-else-if="!items.length && isFiltered"
        icon="search"
        :title="$t('artifactLibrary.noMatches.title')"
        :description="$t('artifactLibrary.noMatches.description')"
      >
        <Button variant="outline" @click="clearFilters">{{ $t('artifactLibrary.clearFilters') }}</Button>
      </EmptyState>

      <EmptyState illustration="3"
        v-else-if="!items.length"
        icon="folder-open"
        :title="$t('artifactLibrary.empty.title')"
        :description="$t('artifactLibrary.empty.description')"
      />

      <template v-else>
        <div class="px-1 pb-1 text-sm text-muted-foreground">{{ $t('artifactLibrary.total', { count: total }) }}</div>
        <section v-for="section in sections" :key="section.group" class="date-section mt-3 first-of-type:mt-0">
          <h3 class="m-0 px-1 pt-2 pb-1.5 text-xs font-medium text-muted-foreground">{{ $t(`artifactLibrary.groups.${section.group}`) }}</h3>
          <ul v-if="viewMode === 'grid'" class="artifact-grid m-0 grid list-none grid-cols-[repeat(auto-fill,minmax(200px,1fr))] gap-3 p-0">
            <li v-for="item in section.items" :key="`${item.message_id}:${item.index}`"
              class="artifact-tile group/tile relative flex min-w-0 cursor-pointer flex-col rounded-xl border bg-card shadow-xs transition-colors hover:bg-accent/50"
              @click="openPreview(item)">
              <button type="button" class="flex min-w-0 flex-1 cursor-pointer flex-col items-center gap-3 border-0 bg-transparent px-3 pt-6 pb-3 text-center text-inherit focus-visible:rounded-xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :title="$t('artifactLibrary.preview')">
                <ArtifactFileIcon class="h-14 w-11.5" :file-name="item.file_name" />
                <span class="w-full min-w-0">
                  <span class="block truncate text-sm font-medium leading-snug text-foreground" :title="item.file_name">{{ item.file_name }}</span>
                  <span class="mt-1 block truncate text-xs text-muted-foreground">
                    {{ formatArtifactSize(item.file_size) }} · {{ formatArtifactDateTime(item.created_at) }}
                  </span>
                </span>
                <span class="flex flex-wrap items-center justify-center gap-1">
                  <Badge variant="info" class="review-tag px-1.5 py-0 font-normal text-foreground" :title="$t('espaceIa.productions.reviewTagTitle')">
                    {{ $t('espaceIa.productions.reviewTag') }}
                  </Badge>
                  <Badge v-if="item.version_count > 1" variant="outline" class="px-1.5 py-0 font-normal">
                    {{ $t('artifactLibrary.versions', { count: item.version_count }) }}
                  </Badge>
                </span>
              </button>
              <div class="flex items-center gap-1 border-t px-2 py-1.5">
                <Button type="button" variant="ghost" size="xs"
                  class="h-auto min-w-0 flex-1 justify-start gap-1 px-1.5 py-1 font-normal text-muted-foreground"
                  :title="$t('artifactLibrary.openSession')" @click.stop="openSession(item)">
                  <MessageSquare class="size-3.5 shrink-0" />
                  <span class="truncate">{{ item.session_title || $t('artifactLibrary.untitledSession') }}</span>
                </Button>
                <Button variant="ghost" size="icon-sm" :disabled="isDownloading(item)" :title="$t('artifactLibrary.download')" :aria-label="$t('artifactLibrary.download')" @click.stop="handleDownload(item)" class="shrink-0 text-muted-foreground"><Spinner v-if="isDownloading(item)" /><Download v-else /></Button>
                <Button variant="ghost" size="icon-sm" :disabled="isDeleting(item)" :title="$t('artifactLibrary.delete')" :aria-label="$t('artifactLibrary.delete')" @click.stop="handleDelete(item)" class="shrink-0 text-muted-foreground hover:bg-destructive/10 hover:text-destructive"><Spinner v-if="isDeleting(item)" /><Trash2 v-else /></Button>
              </div>
            </li>
          </ul>
          <Card v-else class="gap-0 overflow-hidden py-0 shadow-xs">
            <ul class="artifact-rows m-0 list-none divide-y p-0">
              <Item
                v-for="item in section.items"
                :key="`${item.message_id}:${item.index}`"
                as="li"
                size="sm"
                class="artifact-row group/row cursor-pointer flex-nowrap gap-3 rounded-none border-0 hover:bg-accent/50"
                @click="openPreview(item)"
              >
                <button type="button" class="artifact-open flex min-w-0 flex-1 cursor-pointer items-center gap-3 border-0 bg-transparent p-0 text-left text-inherit focus-visible:rounded-sm focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring" :title="$t('artifactLibrary.preview')">
                  <ArtifactFileIcon :file-name="item.file_name" />
                  <span class="min-w-0 flex-1">
                    <span class="block truncate text-sm font-medium leading-snug text-foreground" :title="item.file_name">{{ item.file_name }}</span>
                    <span class="mt-0.5 flex items-center gap-1 overflow-hidden text-xs whitespace-nowrap text-muted-foreground">
                      <span>{{ formatArtifactSize(item.file_size) }}</span>
                      <span class="opacity-60">·</span>
                      <span>{{ formatArtifactDateTime(item.created_at) }}</span>
                      <span class="opacity-60">·</span>
                      <Badge variant="info" class="review-tag px-1.5 py-0 font-normal text-foreground" :title="$t('espaceIa.productions.reviewTagTitle')">
                        {{ $t('espaceIa.productions.reviewTag') }}
                      </Badge>
                      <template v-if="item.version_count > 1">
                        <span class="opacity-60">·</span>
                        <span>{{ $t('artifactLibrary.versions', { count: item.version_count }) }}</span>
                      </template>
                    </span>
                  </span>
                </button>
                <Button
                  type="button"
                  variant="ghost"
                  size="xs"
                  class="session-link h-auto max-w-60 min-w-0 shrink gap-1 px-2 py-1 font-normal text-muted-foreground max-[720px]:hidden"
                  :title="$t('artifactLibrary.openSession')"
                  @click.stop="openSession(item)"
                >
                  <MessageSquare class="size-3.5 shrink-0" />
                  <span class="truncate">{{ item.session_title || $t('artifactLibrary.untitledSession') }}</span>
                </Button>
                <Button variant="ghost" size="icon-sm" :disabled="isDownloading(item)" :title="$t('artifactLibrary.download')" :aria-label="$t('artifactLibrary.download')" @click.stop="handleDownload(item)" class="row-action shrink-0 text-muted-foreground"><Spinner v-if="isDownloading(item)" /><Download v-else /></Button>
                <Button variant="ghost" size="icon-sm" :disabled="isDeleting(item)" :title="$t('artifactLibrary.delete')" :aria-label="$t('artifactLibrary.delete')" @click.stop="handleDelete(item)" class="row-action shrink-0 text-muted-foreground hover:bg-destructive/10 hover:text-destructive"><Spinner v-if="isDeleting(item)" /><Trash2 v-else /></Button>
              </Item>
            </ul>
          </Card>
        </section>

        <div ref="sentinel" class="list-footer flex min-h-10 justify-center pt-3">
          <Spinner v-if="loading" />
          <Button variant="ghost" v-else-if="hasMore" @click="loadMore">
            {{ $t('artifactLibrary.loadMore') }}
          </Button>
        </div>
      </template>
    </div>

    <Sheet v-model:open="previewVisible">
      <SheetContent side="right"
        class="artifact-library-preview gs-ui w-[min(880px,92vw)] max-w-none gap-0 p-0 sm:max-w-none [&>button:last-child]:hidden">
      <SheetHeader class="border-b px-4 py-2.5">
        <SheetTitle class="sr-only">{{ previewItem?.file_name }}</SheetTitle>
        <SheetDescription class="sr-only">{{ $t('espaceIa.productions.reviewTagTitle') }}</SheetDescription>
        <div v-if="previewItem" class="flex w-full min-w-0 items-center gap-2">
          <ArtifactFileIcon class="h-8 w-[26px]" :file-name="previewItem.file_name" />
          <div class="min-w-0 flex-1">
            <div class="truncate text-sm font-semibold leading-snug text-foreground" :title="previewItem.file_name">{{ previewItem.file_name }}</div>
            <Badge variant="info" class="my-0.5 px-1.5 py-0 leading-[18px] font-normal text-foreground">{{ $t('espaceIa.productions.reviewTagTitle') }}</Badge>
            <Button type="button" variant="link" size="xs" class="mt-0.5 flex h-auto max-w-full justify-start gap-1 p-0 font-normal text-muted-foreground no-underline hover:text-foreground hover:no-underline" @click="openSession(previewItem)">
              <MessageSquare class="size-3 shrink-0" />
              <span class="truncate">{{ previewItem.session_title || $t('artifactLibrary.untitledSession') }}</span>
            </Button>
          </div>
          <div ref="previewActions" class="shrink-0" />
          <Button variant="ghost" size="icon-sm" :disabled="isDownloading(previewItem)" :title="$t('artifactLibrary.download')" :aria-label="$t('artifactLibrary.download')" @click="handleDownload(previewItem)" class="text-muted-foreground"><Spinner v-if="isDownloading(previewItem)" /><Download v-else /></Button>
          <Button variant="ghost" size="icon-sm" :disabled="isDeleting(previewItem)" :title="$t('artifactLibrary.delete')" :aria-label="$t('artifactLibrary.delete')" @click="handleDelete(previewItem)" class="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"><Spinner v-if="isDeleting(previewItem)" /><Trash2 v-else /></Button>
          <Button variant="ghost" size="icon-sm" :title="$t('common.close')" :aria-label="$t('common.close')" @click="previewVisible = false" class="text-muted-foreground"><X /></Button>
        </div>
      </SheetHeader>
      <div v-if="previewItem" class="flex min-h-0 flex-1 flex-col p-2">
        <DocumentPreview
          :key="`${previewItem.message_id}:${previewItem.index}`"
          :toolbar-target="previewActions"
          :session-id="previewItem.session_id"
          :message-id="previewItem.message_id"
          :artifact-index="previewItem.index"
          :file-type="previewFileType"
          :file-name="previewItem.file_name"
          :active="previewVisible"
          fill-height
        />
      </div>
      </SheetContent>
    </Sheet>
  </div>
</template>

<script setup lang="ts">
import { Card } from '@/components/ui/card'
import { Download, LayoutGrid, List, MessageSquare, Trash2, X } from '@lucide/vue'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import GsSearchInput from '@/components/gs/GsSearchInput.vue'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Item } from '@/components/ui/item'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { downloadArtifact } from '@/api/chat'
import { deleteArtifactLibraryItem, listArtifactLibrary, type ArtifactLibraryItem } from '@/api/artifacts'
import {
  ARTIFACT_CATEGORIES,
  artifactCategoryExtensions,
  groupArtifactsByDate,
  parseArtifactCategory,
  type ArtifactCategory,
} from '@/utils/artifactLibrary'
import { formatArtifactDateTime, formatArtifactSize } from '@/utils/sessionArtifacts'
import { resolveFilePreviewExt } from '@/utils/filePreview'
import { useConfirmDelete } from '@/components/settings/useConfirmDelete'
import EmptyState from '@/components/EmptyState.vue'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import DocumentPreview from '@/components/document-preview.vue'
import ArtifactFileIcon from '@/views/chat/components/ArtifactFileIcon.vue'
import ProductionsGuide from '@/views/espace-ia/ProductionsGuide.vue'

const PAGE_SIZE = 30
const SEARCH_DEBOUNCE_MS = 300

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const confirmDelete = useConfirmDelete()

// Affichage en liste ou en grille, mémorisé dans ce navigateur.
type ViewMode = 'list' | 'grid'
const VIEW_MODE_KEY = 'gsknora.productions.view'
function readViewMode(): ViewMode {
  try {
    return localStorage.getItem(VIEW_MODE_KEY) === 'grid' ? 'grid' : 'list'
  } catch {
    return 'list'
  }
}
const viewMode = ref<ViewMode>(readViewMode())
function setViewMode(next: ViewMode) {
  viewMode.value = next
  try {
    localStorage.setItem(VIEW_MODE_KEY, next)
  } catch {
    // Stockage indisponible : le choix vaut pour cette visite seulement.
  }
}

const category = ref<ArtifactCategory>(parseArtifactCategory(route.query.type))
const keyword = ref(typeof route.query.q === 'string' ? route.query.q : '')
const items = ref<ArtifactLibraryItem[]>([])
const total = ref(0)
const page = ref(0)
const loading = ref(false)
const loadError = ref(false)
const downloading = reactive<Record<string, boolean>>({})
const deleting = reactive<Record<string, boolean>>({})
const previewItem = ref<ArtifactLibraryItem | null>(null)
const previewVisible = ref(false)
// Comme l'ancien @closed : on vide l'aperçu une fois l'animation de fermeture terminée.
watch(previewVisible, (open) => {
  if (!open) setTimeout(() => { if (!previewVisible.value) previewItem.value = null }, 300)
})
const previewActions = ref<HTMLElement | null>(null)
const scrollRoot = ref<HTMLElement | null>(null)
const sentinel = ref<HTMLElement | null>(null)

const sections = computed(() => groupArtifactsByDate(items.value))
const hasMore = computed(() => items.value.length < total.value)
const isFiltered = computed(() => category.value !== 'all' || keyword.value.trim() !== '')
const previewFileType = computed(() => {
  const item = previewItem.value
  return item ? resolveFilePreviewExt(item.file_name, item.file_type) : ''
})

// Every fetch takes a ticket; a response whose ticket is stale (the filters
// changed while it was in flight) is dropped.
let ticket = 0

async function fetchPage(nextPage: number) {
  const mine = ++ticket
  loading.value = true
  loadError.value = false
  try {
    const res = await listArtifactLibrary({
      keyword: keyword.value,
      fileTypes: artifactCategoryExtensions(category.value),
      page: nextPage,
      pageSize: PAGE_SIZE,
    })
    if (mine !== ticket) return
    const rows = Array.isArray(res?.data) ? res.data : []
    // Deleting a row shifts every later row one page-offset earlier, so an
    // appended page can overlap what is already shown. Drop the repeats rather
    // than rendering an item twice under the same key.
    if (nextPage === 1) {
      items.value = rows
    } else {
      const shown = new Set(items.value.map(itemKey))
      items.value = [...items.value, ...rows.filter((row) => !shown.has(itemKey(row)))]
    }
    total.value = typeof res?.total === 'number' ? res.total : items.value.length
    page.value = nextPage
  } catch (err) {
    if (mine !== ticket) return
    console.error('[ArtifactLibrary] load failed:', err)
    loadError.value = true
    if (nextPage > 1) toast.error(t('artifactLibrary.loadFailed'))
  } finally {
    if (mine === ticket) loading.value = false
  }
}

function reload() {
  items.value = []
  total.value = 0
  page.value = 0
  void fetchPage(1)
}

function loadMore() {
  if (loading.value || !hasMore.value) return
  // Page from how many rows are actually shown, not from the last page number:
  // after a delete those differ, and paging by number would skip a row.
  void fetchPage(Math.floor(items.value.length / PAGE_SIZE) + 1)
}

function syncQuery() {
  const query = { ...route.query }
  if (category.value === 'all') delete query.type
  else query.type = category.value
  const q = keyword.value.trim()
  if (q) query.q = q
  else delete query.q
  void router.replace({ query })
}

function setCategory(next: ArtifactCategory) {
  if (category.value === next) return
  category.value = next
}

function clearFilters() {
  category.value = 'all'
  keyword.value = ''
}

let searchTimer: ReturnType<typeof setTimeout> | null = null
watch(keyword, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    searchTimer = null
    syncQuery()
    reload()
  }, SEARCH_DEBOUNCE_MS)
})
watch(category, () => {
  syncQuery()
  reload()
})

function openPreview(item: ArtifactLibraryItem) {
  previewItem.value = item
  previewVisible.value = true
}

function openSession(item: ArtifactLibraryItem) {
  previewVisible.value = false
  void router.push(`/platform/chat/${item.session_id}`)
}

function itemKey(item: ArtifactLibraryItem) {
  return `${item.message_id}:${item.index}`
}

function isDownloading(item: ArtifactLibraryItem) {
  return !!downloading[itemKey(item)]
}

async function handleDownload(item: ArtifactLibraryItem) {
  const key = itemKey(item)
  if (downloading[key]) return
  downloading[key] = true
  try {
    const blob = await downloadArtifact(item.session_id, item.message_id, item.index)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = item.file_name || 'artifact'
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (err) {
    console.error('[ArtifactLibrary] download failed:', err)
    toast.error(t('artifactLibrary.downloadFailed'))
  } finally {
    downloading[key] = false
  }
}

function isDeleting(item: ArtifactLibraryItem) {
  return !!deleting[itemKey(item)]
}

// A library row is the file, not one regeneration of it, so the confirmation
// says how many versions go with it. The bytes are reclaimed server side, which
// is why this asks at all.
function handleDelete(item: ArtifactLibraryItem) {
  if (isDeleting(item)) return
  confirmDelete({
    title: t('artifactLibrary.deleteTitle'),
    body:
      item.version_count > 1
        ? t('artifactLibrary.deleteConfirmVersions', { name: item.file_name, count: item.version_count })
        : t('artifactLibrary.deleteConfirm', { name: item.file_name }),
    onConfirm: () => performDelete(item),
  })
}

async function performDelete(item: ArtifactLibraryItem) {
  const key = itemKey(item)
  if (deleting[key]) return
  deleting[key] = true
  try {
    await deleteArtifactLibraryItem(item)
    // Splice the row out instead of reloading: this is an infinite list, and a
    // reload would throw away everything the user has scrolled past.
    const at = items.value.findIndex((row) => itemKey(row) === key)
    if (at >= 0) {
      items.value.splice(at, 1)
      total.value = Math.max(0, total.value - 1)
    }
    if (previewItem.value && itemKey(previewItem.value) === key) previewVisible.value = false
    toast.success(t('artifactLibrary.deleted'))
  } catch (err) {
    console.error('[ArtifactLibrary] delete failed:', err)
    toast.error(t('artifactLibrary.deleteFailed'))
  } finally {
    deleting[key] = false
  }
}

// Load the next page as the footer scrolls into view; the footer button
// covers browsers without IntersectionObserver and failed auto-loads.
let observer: IntersectionObserver | null = null
watch(sentinel, (el, prev) => {
  if (prev) observer?.unobserve(prev)
  if (el) observer?.observe(el)
})

onMounted(() => {
  if (typeof IntersectionObserver !== 'undefined') {
    observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting) && !loadError.value) loadMore()
      },
      // Sur mobile (≤ 720 px) toute la page défile, plus .library-main : on observe alors par rapport à l'écran.
      { root: window.matchMedia?.('(max-width: 720px)')?.matches ? null : scrollRoot.value, rootMargin: '200px' },
    )
    if (sentinel.value) observer.observe(sentinel.value)
  }
  void fetchPage(1)
})

onBeforeUnmount(() => {
  observer?.disconnect()
  if (searchTimer) clearTimeout(searchTimer)
  ticket++
})
</script>
