<template>
  <Dialog v-model:open="dialogVisible">
    <DialogContent :show-close-button="false"
      class="cmdk-dialog top-[10vh] translate-y-0 gap-0 overflow-hidden p-0 sm:max-w-[640px]"
      @open-auto-focus.prevent="onDialogOpened"
      @escape-key-down="settingsVisible && $event.preventDefault()">
    <DialogTitle class="sr-only">{{ t('commandPalette.placeholder') }}</DialogTitle>
    <div class="cmdk gs-ui" @keydown="onKeyDown">
      <!-- Input row -->
      <div class="cmdk__input-row">
        <AppIcon name="search" class="cmdk__input-icon" />
        <Badge v-if="activeKbScope" variant="secondary" class="h-[26px] max-w-[220px] gap-1.5 rounded-sm pr-0.5 pl-2 text-sm"
          :title="activeKbScope.name">
          <AppIcon name="folder" :size="12" class="text-muted-foreground" />
          <span class="truncate">{{ activeKbScope.name }}</span>
          <Button type="button" variant="ghost" size="icon-xs" class="size-5 rounded-sm text-muted-foreground hover:text-foreground"
            :title="t('commandPalette.scope.remove')" :aria-label="t('commandPalette.scope.remove')"
            @click="clearKbScope">
            <AppIcon name="close" :size="12" />
          </Button>
        </Badge>
        <Input ref="inputCmp" v-model="query" type="text"
          class="h-auto flex-1 rounded-none border-0 bg-transparent p-0 text-lg shadow-none focus-visible:ring-0 dark:bg-transparent md:text-lg"
          :placeholder="activeKbScope ? t('commandPalette.scope.placeholder') : t('commandPalette.placeholder')"
          autofocus spellcheck="false" @keydown="onInputKeyDown" />
        <span v-if="loading" class="cmdk__input-spinner">
          <Spinner />
        </span>
        <Popover v-model:open="settingsVisible">
          <PopoverTrigger as-child>
          <Button type="button" variant="ghost" size="icon-sm" class="size-7 text-muted-foreground"
            :class="{ 'bg-accent text-foreground': settingsVisible }"
            :title="t('commandPalette.retrieval')" :aria-label="t('retrievalSettings.title')"
            aria-haspopup="dialog" :aria-expanded="settingsVisible">
            <AppIcon name="setting" :size="16" />
          </Button>
          </PopoverTrigger>
          <PopoverContent side="bottom" align="end" class="cmdk-settings-popup z-[3100] w-auto rounded-xl p-0">
            <div class="cmdk-settings-popover" role="dialog" :aria-label="t('retrievalSettings.title')"
              @keydown.stop @keydown.esc.prevent="settingsVisible = false">
              <Button type="button" variant="ghost" size="icon-sm" class="cmdk-settings-popover__close size-7 text-muted-foreground"
                :aria-label="t('commandPalette.hotkey.esc')" @click="settingsVisible = false">
                <AppIcon name="close" :size="16" />
              </Button>
              <RetrievalSettings />
            </div>
          </PopoverContent>
        </Popover>
        <Button type="button" variant="ghost" size="icon-sm" class="size-7 text-muted-foreground"
          :aria-label="t('commandPalette.hotkey.esc')" @click="handleClose">
          <AppIcon name="close" :size="16" />
        </Button>
      </div>

      <!-- Results -->
      <div ref="scrollRef" class="cmdk__results">
        <!-- Empty idle state: recent + quick actions -->
        <template v-if="!query.trim()">
          <ResultGroup v-if="recentQueries.length" :label="t('commandPalette.group.recent')"
            :action="t('commandPalette.clearRecent')" @action="commandPaletteStore.clearRecent()">
            <ResultItem v-for="(q, i) in recentQueries" :key="'r-' + q" icon-name="history"
              :index="flatIndexFor('recent', i)" :selected="selectedIndex === flatIndexFor('recent', i)"
              :shortcut="shortcutFor(flatIndexFor('recent', i))" :title="q" @primary="query = q"
              @hover="selectItemAt($event)" />
          </ResultGroup>

          <ResultGroup :label="t('commandPalette.group.quickActions')">
            <ResultItem v-for="(c, i) in allCommands" :key="'cmd-' + c.id" :index="flatIndexFor('commands', i)"
              :selected="selectedIndex === flatIndexFor('commands', i)"
              :shortcut="shortcutFor(flatIndexFor('commands', i))" :icon-name="c.icon" :title="c.label" @primary="c.run"
              @hover="selectItemAt($event)" />
          </ResultGroup>
        </template>

        <!-- Active search results -->
        <template v-else>
          <!-- Chunks (per file) -->
          <ResultGroup v-if="isGroupVisible('chunks') && fileGroups.length" :label="t('commandPalette.group.chunks')"
            :count="totalChunks">
            <template v-for="(item, i) in flatChunkItems" :key="'c-' + item.file.knowledgeId + '-' + item.chunk.id">
              <ResultItem :index="flatIndexFor('chunks', i)" :selected="selectedIndex === flatIndexFor('chunks', i)"
                :shortcut="shortcutFor(flatIndexFor('chunks', i))" icon-name="file"
                :badge="item.chunk.match_type === 'vector' ? t('commandPalette.match.vector') : t('commandPalette.match.keyword')"
                :badge-variant="item.chunk.match_type === 'vector' ? 'vector' : 'keyword'" :score="item.chunk.score"
                @primary="openChunk(item)" @hover="selectItemAt($event)">
                <template #title>
                  <span class="cmdk-chunk-title">{{ item.file.title }}</span>
                  <Badge v-if="item.file.kbName" variant="secondary" class="rounded-sm font-normal">{{ item.file.kbName }}</Badge>
                </template>
                <template #subtitle>
                  <span v-html="highlight(item.chunk.matched_content || item.chunk.content)" />
                </template>
              </ResultItem>
            </template>
          </ResultGroup>

          <!-- Messages -->
          <ResultGroup v-if="isGroupVisible('messages') && messageGroups.length"
            :label="t('commandPalette.group.messages')" :count="totalMessages">
            <template v-for="(item, i) in flatMessageItems" :key="'m-' + item.msg.request_id">
              <ResultItem :index="flatIndexFor('messages', i)" :selected="selectedIndex === flatIndexFor('messages', i)"
                :shortcut="shortcutFor(flatIndexFor('messages', i))" icon-name="chat" :score="item.msg.score"
                @primary="openMessage(item)" @hover="selectItemAt($event)">
                <template #title>
                  <span>{{ item.group.sessionTitle || t('commandPalette.untitledSession') }}</span>
                </template>
                <template #subtitle>
                  <Badge variant="secondary" class="mr-1.5 rounded-sm px-1.5 py-0 font-semibold">{{ item.msg.query_content ? 'Q' : 'A' }}</Badge>
                  <span v-html="highlight(item.msg.query_content || item.msg.answer_content)" />
                </template>
              </ResultItem>
            </template>
          </ResultGroup>

          <!-- KB name matches -->
          <ResultGroup v-if="isGroupVisible('kbs') && kbMatches.length" :label="t('commandPalette.group.kbs')">
            <ResultItem v-for="(kb, i) in kbMatches" :key="'k-' + kb.id" :index="flatIndexFor('kbs', i)"
              :selected="selectedIndex === flatIndexFor('kbs', i)" :shortcut="shortcutFor(flatIndexFor('kbs', i))"
              icon-name="folder" :title="kb.name" @primary="openKb(kb.id)" @hover="selectItemAt($event)" />
          </ResultGroup>

          <!-- Agent matches -->
          <ResultGroup v-if="isGroupVisible('agents') && agentMatches.length" :label="t('commandPalette.group.agents')">
            <ResultItem v-for="(a, i) in agentMatches" :key="'a-' + a.id" :index="flatIndexFor('agents', i)"
              :selected="selectedIndex === flatIndexFor('agents', i)" :shortcut="shortcutFor(flatIndexFor('agents', i))"
              icon-name="user-circle" :title="a.name" :subtitle="a.description" @primary="openAgent(a.id)"
              @hover="selectItemAt($event)" />
          </ResultGroup>

          <!-- Session (chat) title matches -->
          <ResultGroup v-if="isGroupVisible('sessions') && sessionMatches.length"
            :label="t('commandPalette.group.sessionsByTitle')">
            <ResultItem v-for="(s, i) in sessionMatches" :key="'s-' + s.id" :index="flatIndexFor('sessions', i)"
              :selected="selectedIndex === flatIndexFor('sessions', i)"
              :shortcut="shortcutFor(flatIndexFor('sessions', i))" icon-name="chat" :title="s.title"
              @primary="openSession(s.id)" @hover="selectItemAt($event)" />
          </ResultGroup>

          <!-- Commands matching the query -->
          <ResultGroup v-if="isGroupVisible('commands') && filteredCommands.length"
            :label="t('commandPalette.group.commands')">
            <ResultItem v-for="(c, i) in filteredCommands" :key="'fcmd-' + c.id" :index="flatIndexFor('commands', i)"
              :selected="selectedIndex === flatIndexFor('commands', i)"
              :shortcut="shortcutFor(flatIndexFor('commands', i))" :icon-name="c.icon" :title="c.label" @primary="c.run"
              @hover="selectItemAt($event)" />
          </ResultGroup>

          <!-- No results -->
          <div v-if="!loading && !hasAnyResults && hasSearched" class="cmdk__empty">
            <p>{{ t('commandPalette.empty.noResults') }}</p>
            <div class="cmdk__empty-actions">
              <Button variant="outline" size="sm" class="text-primary" @click="askAi">
                <AppIcon name="chat" :size="14" />
                {{ t('commandPalette.empty.askAi') }}
              </Button>
              <Button variant="outline" size="sm" @click="settingsVisible = true">
                <AppIcon name="setting" :size="14" />
                {{ t('commandPalette.empty.adjustRetrieval') }}
              </Button>
            </div>
          </div>
        </template>
      </div>

      <!-- Hotkey footer -->
      <div class="cmdk__footer">
        <span class="cmdk__hotkey"><Kbd>↑</Kbd><Kbd>↓</Kbd> {{ t('commandPalette.hotkey.select') }}</span>
        <span class="cmdk__hotkey"><Kbd>↵</Kbd> {{ t('commandPalette.hotkey.enter') }}</span>
        <span class="cmdk__hotkey"><Kbd>⌘</Kbd><Kbd>1</Kbd>-<Kbd>9</Kbd> {{ t('commandPalette.hotkey.cmdNumber')
          }}</span>
        <span class="cmdk__hotkey"><Kbd>⌘</Kbd><Kbd>↵</Kbd> {{ t('commandPalette.hotkey.cmdEnter') }}</span>
        <span class="cmdk__hotkey"><Kbd>Esc</Kbd> {{ t('commandPalette.hotkey.esc') }}</span>
      </div>
    </div>

    </DialogContent>
  </Dialog>
  <Sheet v-if="sourceTarget" :open="true" @update:open="(open: boolean) => { if (!open) sourceTarget = null }">
    <SheetContent side="right" class="gs-ui w-[min(960px,100vw)] max-w-[100vw] gap-0 p-0 sm:max-w-[100vw]">
      <SheetHeader class="border-b px-4 py-3">
        <SheetTitle>{{ t('chat.referenceSourceView') }}</SheetTitle>
        <SheetDescription class="sr-only">{{ t('chat.referenceSourceView') }}</SheetDescription>
      </SheetHeader>
      <div class="min-h-0 flex-1 overflow-auto">
        <ChatReferenceSourceView :target="sourceTarget" :active="true" @unavailable="openSourceDocument" />
      </div>
    </SheetContent>
  </Sheet>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Spinner } from '@/components/ui/spinner'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { computed, defineAsyncComponent, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useCommandPaletteStore } from '@/stores/commandPalette'
import { useAuthStore } from '@/stores/auth'
import { useDeploymentCapabilitiesStore } from '@/stores/deploymentCapabilities'
import { useCmdkSearch, type CmdkFileGroup, type CmdkChunk, type CmdkMsgGroup } from './GlobalCommandPalette/useSearch'
import { highlightText } from './GlobalCommandPalette/useHighlight'
import { useStartChat } from './GlobalCommandPalette/useStartChat'
import { buildCommands, filterCommands } from './GlobalCommandPalette/commands'
import ResultGroup from './GlobalCommandPalette/ResultGroup.vue'
import ResultItem from './GlobalCommandPalette/ResultItem.vue'
import RetrievalSettings from '@/views/settings/RetrievalSettings.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Kbd } from '@/components/ui/kbd'
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import type { MessageSearchGroupItem } from '@/api/chat-history'

import type { ReferenceSourceTarget } from '@/utils/referenceSources'

const ChatReferenceSourceView = defineAsyncComponent(() => import('./ChatReferenceSourceView.vue'))
const sourceTarget = ref<ReferenceSourceTarget | null>(null)
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const commandPaletteStore = useCommandPaletteStore()
const authStore = useAuthStore()
const deploymentCapabilities = useDeploymentCapabilitiesStore()
const { open, initialQuery, recentQueries } = storeToRefs(commandPaletteStore)
const { startChat } = useStartChat()

// Per-group display caps — keep the palette compact.
const CHUNK_LIMIT = 5
const MSG_LIMIT = 4

// Active KB scope: when the palette opens on a KB detail page, we default to
// searching within that KB. The user can remove the chip to expand scope.
const activeKbScope = ref<{ id: string; name: string } | null>(null)
const scopeDismissed = ref(false) // user clicked ✕, remember for this session

const {
  query, loading, hasSearched,
  fileGroups, messageGroups, kbMatches,
  knowledgeBases,
  agentMatches, sessionMatches,
  totalChunks, totalMessages,
  clearResults,
} = useCmdkSearch({
  lockedKbIds: () => (activeKbScope.value ? [activeKbScope.value.id] : []),
  agentsEnabled: () => deploymentCapabilities.isSupported('agents'),
})

const settingsVisible = ref(false)
// Input shadcn : la ref pointe sur le composant, l'élément <input> est son $el.
const inputCmp = ref<{ $el: HTMLInputElement } | null>(null)
const inputRef = computed<HTMLInputElement | null>(() => inputCmp.value?.$el ?? null)
const scrollRef = ref<HTMLElement | null>(null)

// Selection is identity-based (by item key) rather than positional, so
// results arriving asynchronously (e.g. slow KB search) can't silently
// reassign the user's highlight to a different row. `selectedIndex` is
// derived: it's the current position of `selectedKey` in flatItems, or 0 if
// the selected item is gone.
const selectedKey = ref<string | null>(null)

// Proxy the store's `open` to the Dialog v-model.
const dialogVisible = computed<boolean>({
  get: () => open.value,
  set: (v) => {
    if (!v) handleClose()
  },
})

// Flatten visible items into one indexable list for keyboard nav.
interface FlatChunkItem { kind: 'chunk'; file: CmdkFileGroup; chunk: CmdkChunk }
interface FlatMsgItem { kind: 'msg'; group: CmdkMsgGroup; msg: MessageSearchGroupItem }

const flatChunkItems = computed<FlatChunkItem[]>(() => {
  const out: FlatChunkItem[] = []
  for (const f of fileGroups.value) {
    for (const c of f.chunks) {
      out.push({ kind: 'chunk', file: f, chunk: c })
      if (out.length >= CHUNK_LIMIT) return out
    }
  }
  return out
})

const flatMessageItems = computed<FlatMsgItem[]>(() => {
  const out: FlatMsgItem[] = []
  for (const g of messageGroups.value) {
    for (const m of g.items) {
      out.push({ kind: 'msg', group: g, msg: m })
      if (out.length >= MSG_LIMIT) return out
    }
  }
  return out
})

// ─── Commands ───
// All palette commands live in a shared module so quick-action (empty state)
// and the "commands" tab can use the same data.
const allCommands = computed(() => {
  const cmds = buildCommands({
    router,
    t,
    close: () => commandPaletteStore.closePalette(),
  })
  return cmds.filter((command) => {
    if (command.id === 'open-agents') {
      return deploymentCapabilities.isSupported('agents')
    }
    if (command.id === 'open-organizations') {
      return authStore.hasRole('admin') && deploymentCapabilities.isSupported('organizations')
    }
    return true
  })
})

const filteredCommands = computed(() => filterCommands(allCommands.value, query.value))

// Stable index layout — keep group order consistent so flatIndexFor is cheap.
// Groups always render in the same order; individual groups hide themselves
// when their backing list is empty, so users with nothing to show don't see
// empty headers.
const groupOrder = computed<readonly string[]>(() => {
  if (!query.value.trim()) {
    // Empty state: recents + full command list.
    return ['recent', 'commands'] as const
  }
  if (activeKbScope.value) {
    // Scoped to one KB: only chunks make sense (messages disabled in useSearch).
    return ['chunks'] as const
  }
  return ['chunks', 'messages', 'kbs', 'agents', 'sessions', 'commands'] as const
})

const groupSizes = computed<Record<string, number>>(() => ({
  recent: recentQueries.value.length,
  commands: query.value.trim() ? filteredCommands.value.length : allCommands.value.length,
  chunks: flatChunkItems.value.length,
  messages: flatMessageItems.value.length,
  kbs: kbMatches.value.length,
  agents: agentMatches.value.length,
  sessions: sessionMatches.value.length,
}))

const flatIndexFor = (group: string, localIndex: number): number => {
  let base = 0
  for (const g of groupOrder.value) {
    if (g === group) return base + localIndex
    base += groupSizes.value[g] || 0
  }
  return base + localIndex
}

/**
 * Unified flattened list driving keyboard nav, ⌘N shortcuts and the primary
 * action. Each entry carries a stable `key` (so selection survives async
 * result arrivals) plus a `run` callback. Order follows `groupOrder`.
 */
interface FlatItem {
  key: string
  group: string
  run: (ev?: { cmd: boolean }) => void
}

const flatItems = computed<FlatItem[]>(() => {
  const out: FlatItem[] = []
  for (const g of groupOrder.value) {
    if (g === 'recent') {
      recentQueries.value.forEach((q, i) => {
        out.push({
          key: `recent:${i}:${q}`,
          group: g,
          run: () => { query.value = q },
        })
      })
    } else if (g === 'commands') {
      const list = query.value.trim() ? filteredCommands.value : allCommands.value
      list.forEach((cmd) => {
        out.push({ key: `cmd:${cmd.id}`, group: g, run: () => cmd.run() })
      })
    } else if (g === 'chunks') {
      flatChunkItems.value.forEach((item) => {
        out.push({
          key: `chunk:${item.chunk.id}`,
          group: g,
          run: (ev) => (ev?.cmd ? cmdEnterChunk(item) : openChunk(item)),
        })
      })
    } else if (g === 'messages') {
      flatMessageItems.value.forEach((item) => {
        out.push({
          key: `msg:${item.msg.request_id}`,
          group: g,
          run: () => openMessage(item),
        })
      })
    } else if (g === 'kbs') {
      kbMatches.value.forEach((kb) => {
        out.push({ key: `kb:${kb.id}`, group: g, run: () => openKb(kb.id) })
      })
    } else if (g === 'agents') {
      agentMatches.value.forEach((a) => {
        out.push({ key: `agent:${a.id}`, group: g, run: () => openAgent(a.id) })
      })
    } else if (g === 'sessions') {
      sessionMatches.value.forEach((s) => {
        out.push({ key: `session:${s.id}`, group: g, run: () => openSession(s.id) })
      })
    }
  }
  return out
})

const totalItems = computed(() => flatItems.value.length)

/** Derived: position of the currently-selected item, or 0 if it no longer exists. */
const selectedIndex = computed<number>(() => {
  if (!selectedKey.value) return 0
  const idx = flatItems.value.findIndex((it) => it.key === selectedKey.value)
  return idx >= 0 ? idx : 0
})

const hasAnyResults = computed(() => {
  // "Any result" means at least one of the groups visible under the current
  // state has items. The empty-state message should only appear when the user
  // really has nothing to click on.
  for (const g of groupOrder.value) {
    if ((groupSizes.value[g] || 0) > 0) return true
  }
  return false
})

/** Whether a named group should be rendered under the current state. */
const isGroupVisible = (name: string): boolean => groupOrder.value.includes(name as never)

// ─── Navigation helpers ───

const primaryActionForSelected = (ev?: { cmd: boolean }) => {
  const item = flatItems.value[selectedIndex.value]
  item?.run(ev)
}

const openChunk = (item: FlatChunkItem) => {
  commandPaletteStore.pushRecent(query.value)
  commandPaletteStore.closePalette()
  if (!item.file.kbId) return
  sourceTarget.value = {
    chunkId: item.chunk.id,
    knowledgeId: item.file.knowledgeId,
    knowledgeBaseId: item.file.kbId,
    title: item.file.title,
    content: item.chunk.content,
  }
}

const openSourceDocument = () => {
  const target = sourceTarget.value
  sourceTarget.value = null
  if (!target?.knowledgeBaseId) return
  const currentKbId = typeof route.params.kbId === 'string' ? route.params.kbId : ''
  // If the user is already on this KB page, router.push to the same path+query
  // is a no-op (vue-router dedupes identical navigations), so the document
  // auto-open logic never fires. Dispatch a global event that KnowledgeBase.vue
  // listens for instead; this also avoids reloading the KB list on every click.
  if (currentKbId === target.knowledgeBaseId) {
    window.dispatchEvent(
      new CustomEvent('weknora:open-knowledge', {
        detail: { kbId: target.knowledgeBaseId, knowledgeId: target.knowledgeId },
      }),
    )
    return
  }
  router.push({
    path: `/platform/knowledge-bases/${target.knowledgeBaseId}`,
    query: { knowledge_id: target.knowledgeId },
  })
}

const cmdEnterChunk = (item: FlatChunkItem) => {
  commandPaletteStore.pushRecent(query.value)
  commandPaletteStore.closePalette()
  const kbIds = item.file.kbId ? [item.file.kbId] : []
  startChat(query.value, kbIds, [item.file.knowledgeId])
}

const openMessage = (item: FlatMsgItem) => {
  commandPaletteStore.pushRecent(query.value)
  commandPaletteStore.closePalette()
  if (item.group.sessionId) {
    router.push(`/platform/chat/${item.group.sessionId}`)
  }
}

const openKb = (kbId: string) => {
  commandPaletteStore.pushRecent(query.value)
  commandPaletteStore.closePalette()
  router.push(`/platform/knowledge-bases/${kbId}`)
}

// Agents have no standalone detail route; the natural "jump" is opening a new
// chat pre-scoped to that agent — the agent editor is a modal that requires
// more context (permissions, edit intent) so we don't trigger it from ⌘K.
const openAgent = (agentId: string) => {
  commandPaletteStore.pushRecent(query.value)
  commandPaletteStore.closePalette()
  router.push({ path: '/platform/creatChat', query: { agent_id: agentId } })
}

const openSession = (sessionId: string) => {
  if (!sessionId) return
  commandPaletteStore.pushRecent(query.value)
  commandPaletteStore.closePalette()
  router.push(`/platform/chat/${sessionId}`)
}

const askAi = () => {
  if (!query.value.trim()) return
  commandPaletteStore.pushRecent(query.value)
  commandPaletteStore.closePalette()
  startChat(query.value)
}

const highlight = (text: string) => highlightText(text, query.value)

// ─── Keyboard navigation ───

const scrollSelectedIntoView = () => {
  nextTick(() => {
    const el = scrollRef.value?.querySelector<HTMLElement>(`[data-cmdk-index="${selectedIndex.value}"]`)
    el?.scrollIntoView({ block: 'nearest' })
  })
}

const moveSelection = (delta: number) => {
  const total = totalItems.value
  if (total === 0) return
  const next = (selectedIndex.value + delta + total) % total
  selectedKey.value = flatItems.value[next]?.key || null
  scrollSelectedIntoView()
}

const selectItemAt = (idx: number) => {
  const item = flatItems.value[idx]
  if (!item) return
  selectedKey.value = item.key
}

/**
 * Return the ⌘N shortcut digit for the item at the given flat index, or
 * undefined if it's past the 9th slot. The ResultItem renders a kbd hint
 * iff this is defined, which is the only cue the user has that ⌘1-9 works.
 */
const shortcutFor = (flatIndex: number): number | undefined => {
  if (flatIndex < 0 || flatIndex > 8) return undefined
  return flatIndex + 1
}

const onKeyDown = (e: KeyboardEvent) => {
  if (settingsVisible.value && e.key === 'Escape') {
    e.preventDefault()
    settingsVisible.value = false
    return
  }
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    moveSelection(1)
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    moveSelection(-1)
  } else if (
    (e.metaKey || e.ctrlKey) &&
    e.key >= '1' && e.key <= '9'
  ) {
    // ⌘1-9 — jump straight to the Nth visible item (shortcut badge on each
    // row reveals the binding). No modifier combos with ⌘Enter: digits take
    // precedence because ⌘+digit can't be confused with ⌘+enter.
    const n = parseInt(e.key, 10)
    const item = flatItems.value[n - 1]
    if (item) {
      e.preventDefault()
      item.run({ cmd: false })
    }
  } else if (e.key === 'Enter') {
    e.preventDefault()
    primaryActionForSelected({ cmd: e.metaKey || e.ctrlKey })
  } else if (e.key === 'Escape') {
    e.preventDefault()
    handleClose()
  }
}

// Keys handled specifically on the input element. Main purpose: let the user
// escape a KB scope chip with the keyboard. Mirrors how chat apps treat
// pill/tag tokens — Backspace on an empty input removes the preceding chip.
const onInputKeyDown = (e: KeyboardEvent) => {
  if (
    e.key === 'Backspace' &&
    !query.value &&
    activeKbScope.value
  ) {
    e.preventDefault()
    clearKbScope()
  }
}

const handleClose = () => {
  settingsVisible.value = false
  commandPaletteStore.closePalette()
}

// ─── Global ⌘K shortcut ───

const isEditingElement = (el: EventTarget | null): boolean => {
  if (!el) return false
  const node = el as HTMLElement
  const tag = (node.tagName || '').toUpperCase()
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return true
  if (node.isContentEditable) return true
  return false
}

const onGlobalKey = (e: KeyboardEvent) => {
  const isCmd = e.metaKey || e.ctrlKey
  if (isCmd && e.key.toLowerCase() === 'k') {
    // Always allow ⌘K to open, even from an input.
    e.preventDefault()
    if (open.value) handleClose()
    else commandPaletteStore.openPalette('')
    return
  }
  // Plain "/" opens the palette when nothing is focused.
  if (e.key === '/' && !open.value && !isEditingElement(e.target)) {
    e.preventDefault()
    commandPaletteStore.openPalette('')
  }
}

// When the palette opens programmatically (from router redirect or elsewhere),
// sync the query and initialize scope. Focus is moved to the input by
// `onDialogOpened` once the dialog's enter animation has finished — doing it
// here in a plain `nextTick` is too early for t-dialog (the input may not be
// attached to the document yet, so `.focus()` silently no-ops).
watch(() => route.fullPath, () => { sourceTarget.value = null })

watch(open, (val) => {
  if (val) {
    sourceTarget.value = null
    query.value = initialQuery.value || ''
    selectedKey.value = null
    // Infer KB scope from current route. Reset scopeDismissed on each open so
    // the default behavior is "scope to current KB unless user clicks ✕".
    scopeDismissed.value = false
    const kbIdFromRoute = typeof route.params.kbId === 'string' ? route.params.kbId : ''
    if (kbIdFromRoute) {
      // Best-effort name resolution; falls back to short id.
      const match = knowledgeBases.value.find((k) => k.id === kbIdFromRoute)
      activeKbScope.value = {
        id: kbIdFromRoute,
        name: match?.name || kbIdFromRoute,
      }
    } else {
      activeKbScope.value = null
    }
  } else {
    clearResults()
    query.value = ''
    settingsVisible.value = false
    activeKbScope.value = null
  }
})

// Fired by t-dialog after its open animation finishes — DOM is guaranteed
// attached, focus sticks. We also schedule a couple of retries because
// some browsers defer focus when the dialog is mid-layout; costs nothing.
const focusInputWithRetry = () => {
  const tryFocus = () => {
    const el = inputRef.value
    if (!el) return false
    el.focus()
    // Move cursor to end so an initialQuery is editable, not overwritten.
    if (typeof el.setSelectionRange === 'function' && el.value) {
      const len = el.value.length
      try { el.setSelectionRange(len, len) } catch { /* not all input types support this */ }
    }
    return document.activeElement === el
  }
  if (tryFocus()) return
  requestAnimationFrame(() => {
    if (tryFocus()) return
    setTimeout(tryFocus, 50)
  })
}

const onDialogOpened = () => {
  focusInputWithRetry()
}

// Once KB list loads, backfill the scope name if we only had an id at open time.
watch(knowledgeBases, (list) => {
  if (activeKbScope.value && activeKbScope.value.name === activeKbScope.value.id) {
    const match = list.find((k) => k.id === activeKbScope.value!.id)
    if (match) activeKbScope.value = { id: match.id, name: match.name }
  }
})

const clearKbScope = () => {
  activeKbScope.value = null
  scopeDismissed.value = true
  nextTick(() => inputRef.value?.focus())
}

onMounted(() => {
  window.addEventListener('keydown', onGlobalKey)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onGlobalKey)
})
</script>

<style lang="less" scoped>
.cmdk {
  display: flex;
  flex-direction: column;
  gap: 0;
  min-height: 320px;
  max-height: 60vh;
}

.cmdk__input-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
}

.cmdk__input-icon {
  color: var(--muted-foreground);
  font-size: var(--app-text-xl);
}

.cmdk__input-spinner {
  display: flex;
  align-items: center;
}

.cmdk__results {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 6px 4px;
}

.cmdk__empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 40px 20px 20px;
  color: var(--muted-foreground);
  font-size: var(--app-text-md);

  p {
    margin: 0;
  }
}

.cmdk__empty-actions {
  display: flex;
  gap: 8px;
}

.cmdk__footer {
  display: flex;
  gap: 16px;
  padding: 8px 14px;
  border-top: 1px solid var(--border);
  font-size: var(--app-text-xs);
  color: var(--muted-foreground);
  flex-wrap: wrap;
}

.cmdk__hotkey {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.cmdk-chunk-title {
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>

<style lang="less">

.cmdk-settings-popover {
  position: relative;
  width: min(420px, calc(100vw - 32px));
  max-height: min(680px, calc(100dvh / var(--app-zoom, 1) - 140px));
  overflow-y: auto;
  overscroll-behavior: contain;
  box-sizing: border-box;
  padding: 12px 14px 14px;
  &__close { position: absolute; top: 12px; right: 12px; }
}
</style>
