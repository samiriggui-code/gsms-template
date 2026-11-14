<template>
  <Popover v-model:open="panelVisible">
    <PopoverTrigger as-child>
      <slot :count="badgeCount" :open="panelVisible" />
    </PopoverTrigger>
    <PopoverContent :side="isNarrow ? 'top' : 'right'" align="end" :side-offset="8" :collision-padding="8"
      class="z-[3000] flex w-[min(24rem,calc(100vw-1rem))] flex-col overflow-hidden rounded-xl p-0"
      :style="{ maxHeight: 'min(34rem, calc(100dvh - 6rem))' }">
      <div class="flex items-center justify-between gap-2 border-b px-4 py-3" :aria-label="t('notifications.title')">
        <span class="text-sm font-semibold text-foreground">{{ t('notifications.title') }}</span>
        <div class="flex items-center gap-1">
          <Button v-if="unread > 0" variant="ghost" size="sm" class="h-7 px-2 text-xs" :disabled="busy" @click="markAllRead">{{ t('notifications.markAllRead') }}</Button>
          <Button v-if="readCount > 0" variant="ghost" size="sm" class="h-7 px-2 text-xs" :disabled="busy" @click="confirmClearRead">{{ t('notifications.clearRead') }}</Button>
        </div>
      </div>
      <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain p-2">
        <section v-if="pendingCount" class="mb-3">
          <h3 class="flex items-center gap-1.5 px-2 pt-1 pb-2 text-xs font-medium text-muted-foreground">
            {{ t('notifications.pending') }}
            <span class="rounded-full bg-primary/10 px-1.5 text-[11px] leading-4 text-primary">{{ pendingCount }}</span>
          </h3>
          <button v-if="pendingInvitationCount > 0" type="button" class="gs-notif-row" @click="openInvitations">
            <UserPlus class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
            <span class="flex min-w-0 flex-1 flex-col gap-0.5">
              <span class="truncate text-sm font-medium text-foreground">{{ t('tenantInvitation.inboxTooltip') }}</span>
              <span class="text-xs text-muted-foreground">{{ t('notifications.pendingInvitations', { count: pendingInvitationCount }) }}</span>
            </span>
            <span class="inline-flex shrink-0 items-center gap-0.5 self-center text-xs font-medium text-primary">{{ t('notifications.handle') }}<ChevronRight class="size-3" aria-hidden="true" /></span>
          </button>
          <button v-for="item in pending" :key="item.id" type="button" class="gs-notif-row" @click="openPending(item)">
            <ShieldCheck v-if="item.kind === 'tool_approval'" class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
            <MessageSquare v-else class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
            <span class="flex min-w-0 flex-1 flex-col gap-0.5">
              <span class="truncate text-sm font-medium text-foreground">{{ item.title }}</span>
              <span class="text-xs text-muted-foreground">{{ pendingLabel(item.kind) }}</span>
            </span>
            <span class="inline-flex shrink-0 items-center gap-0.5 self-center text-xs font-medium text-primary">
              {{ item.kind === 'tool_approval' ? t('notifications.review') : t('notifications.handle') }}<ChevronRight class="size-3" aria-hidden="true" />
            </span>
          </button>
        </section>
        <section>
          <h3 class="flex items-center gap-1.5 px-2 pt-1 pb-2 text-xs font-medium text-muted-foreground">
            {{ t('notifications.history') }}
            <span v-if="unread" class="text-primary">· {{ t('notifications.unreadCount', { count: unread }) }}</span>
          </h3>
          <Button v-if="hasNew" variant="outline" size="sm" class="mb-2 w-full" :disabled="loading || busy" @click="refresh(true)">
            {{ t('notifications.newItems') }}
          </Button>
          <template v-for="item in items" :key="item.id">
            <button type="button" class="gs-notif-row" :disabled="busy" @click="open(item)">
              <span class="mt-1.5 size-2 shrink-0 rounded-full" :class="item.read_at ? 'bg-transparent' : 'bg-primary'"
                :aria-label="item.read_at ? undefined : t('notifications.unread')" />
              <span class="flex min-w-0 flex-1 flex-col gap-1">
                <span class="text-sm text-foreground" :class="item.read_at ? '' : 'font-medium'">{{ item.title }}</span>
                <span v-if="item.body" class="line-clamp-2 text-xs text-muted-foreground">{{ item.body }}</span>
                <span class="flex items-center justify-between gap-2 text-xs text-muted-foreground">
                  <span class="inline-flex min-w-0 items-center gap-1 truncate"
                    :class="{ 'text-destructive': item.kind === 'automation.failed' }">
                    <AppIcon :name="historyIcon(item.kind)" :size="12" />{{ kindLabel(item.kind) }}
                  </span>
                  <time class="shrink-0 tabular-nums" :datetime="item.created_at">{{ formatTime(item.created_at) }}</time>
                </span>
              </span>
            </button>
            <Button v-if="briefTarget(item)" variant="ghost" size="sm" class="mb-1 ml-6 h-7 gap-1.5 px-2 text-xs text-primary"
              :disabled="busy" @click="listen(item)">
              <Volume2 class="size-3.5" aria-hidden="true" />{{ listenLabel }}
            </Button>
          </template>
          <div v-if="!items.length && !loading && !loadError" class="flex flex-col items-center gap-2 px-4 py-8 text-center">
            <span class="flex size-10 items-center justify-center rounded-full bg-muted"><BellOff class="size-5 text-muted-foreground" aria-hidden="true" /></span>
            <p class="text-sm text-muted-foreground">{{ t('notifications.empty') }}</p>
          </div>
          <div v-if="loadError" class="flex flex-col items-center gap-2 px-4 py-6 text-center text-sm text-muted-foreground" role="status">
            {{ t('notifications.loadError') }}
            <Button variant="outline" size="sm" :disabled="loading || busy" @click="retry">{{ t('common.retry') }}</Button>
          </div>
          <div v-if="loading" class="flex justify-center p-3"><Spinner /></div>
          <Button v-else-if="nextCursor && !loadError" variant="ghost" size="sm" class="mt-1 w-full" :disabled="busy" @click="loadMore">
            {{ t('common.loadMore') }}
          </Button>
        </section>
      </div>
    </PopoverContent>
  </Popover>
  <MyInvitationsDialog v-model:visible="dialogVisible" />
  <Teleport to="body">
    <TransitionGroup name="notification-banner" tag="div" class="notification-banners" aria-live="polite"
      :aria-label="t('notifications.title')" @mouseenter="setBannerHover(true)" @mouseleave="setBannerHover(false)"
      @focusin="setBannerFocus" @focusout="setBannerFocus">
      <article v-for="banner in banners" :key="banner.key" class="notification-banner"
        :class="{ 'is-pending': banner.type === 'pending' }">
        <button type="button" class="notification-banner__content" :disabled="busy" @click="openBanner(banner)">
          <span class="notification-banner__body">
            <span class="notification-banner__meta">
              <AppIcon class="notification-banner__icon" :class="{
                'is-success': banner.item.kind === 'automation.succeeded',
                'is-error': banner.item.kind === 'automation.failed',
                'is-warning': banner.type === 'pending' || banner.item.kind === 'automation.paused',
              }" :name="banner.type === 'pending' ? 'secured' : historyIcon(banner.item.kind)" :size="13" />
              <span class="notification-banner__label">
                {{ banner.type === 'pending' ? pendingLabel(banner.item.kind) : kindLabel(banner.item.kind) }}
              </span>
              <time class="notification-banner__time" :datetime="banner.item.created_at">{{ bannerTime(banner.item.created_at) }}</time>
            </span>
            <span class="notification-banner__title">{{ banner.item.title }}</span>
            <span v-if="banner.type === 'result' && banner.item.body" class="notification-banner__summary">{{ notificationPreview(banner.item.body) }}</span>
          </span>
        </button>
        <button v-if="banner.type === 'result' && briefTarget(banner.item)" type="button"
          class="notification-listen notification-listen--banner" :disabled="busy"
          @click="dismissBanner(banner.key); listen(banner.item)">
          <AppIcon name="sound" :size="14" aria-hidden="true" />{{ listenLabel }}
        </button>
        <button type="button" class="notification-banner__close" :aria-label="t('common.close')" @click="dismissBanner(banner.key)">
          <AppIcon name="close" :size="14" />
        </button>
      </article>
    </TransitionGroup>
  </Teleport>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Spinner } from '@/components/ui/spinner'
import { Button } from '@/components/ui/button'
import { BellOff, ChevronRight, MessageSquare, ShieldCheck, UserPlus, Volume2 } from '@lucide/vue'
import { useMediaQuery } from '@vueuse/core'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { confirmDialog } from '@/lib/confirm'
import { useAuthStore } from '@/stores/auth'
import MyInvitationsDialog from '@/components/MyInvitationsDialog.vue'
import { notificationPreview } from '@/utils/notificationPreview'
import { briefTarget, notificationActions, BRIEF_READY_KIND } from '@/views/espace-ia/briefs'
import { listenToBrief } from '@/views/espace-ia/useBriefReader'
import { useAssistantStore } from '@/stores/assistant'
import { clearReadNotifications, listNotifications, markNotificationsRead, type AppNotification, type NotificationPage, type PendingNotification } from '@/api/automation'

const POLL_MS = 60_000
// Sur téléphone, le panneau s'ouvre au-dessus de la cloche (pas de place à droite).
const isNarrow = useMediaQuery('(max-width: 768px)')
const authStore = useAuthStore()
const router = useRouter()
const { t, te, locale } = useI18n()
const pendingInvitationCount = computed(() => authStore.pendingInvitationCount)
const items = ref<AppNotification[]>([])
const pending = ref<PendingNotification[]>([])
const unread = ref(0)
const readCount = ref(0)
const pendingCount = computed(() => pendingInvitationCount.value + pending.value.length)
const badgeCount = computed(() => pendingCount.value + unread.value)
const nextCursor = ref('')
const historyExpanded = ref(false)
const hasNew = ref(false)
const loading = ref(false)
const busy = ref(false)
const loadError = ref<'' | 'refresh' | 'more'>('')
const dialogVisible = ref(false)
const panelVisible = ref(false)
let version = 0
let timer: ReturnType<typeof setInterval> | undefined
type NotificationBanner = { key: string } & (
  { type: 'pending'; item: PendingNotification } | { type: 'result'; item: AppNotification }
)
const banners = ref<NotificationBanner[]>([])
const seenBanners = new Set<string>()
const bannerTimers = new Map<string, ReturnType<typeof setTimeout>>()
let bannersInitialized = false
let newestNotificationTime = 0
let bannersPaused = false
let bannerHovered = false
let bannerFocused = false

function setBannerHover(hovered: boolean) {
  bannerHovered = hovered
  if (bannerHovered || bannerFocused) pauseBanners()
  else resumeBanners()
}
function setBannerFocus(event: FocusEvent) {
  bannerFocused = event.type === 'focusin' || !!(event.currentTarget as HTMLElement).contains(event.relatedTarget as Node | null)
  if (bannerHovered || bannerFocused) pauseBanners()
  else resumeBanners()
}

function dismissBanner(key: string) {
  clearTimeout(bannerTimers.get(key))
  bannerTimers.delete(key)
  banners.value = banners.value.filter(banner => banner.key !== key)
}
function pauseBanners() {
  bannersPaused = true
  for (const timeout of bannerTimers.values()) clearTimeout(timeout)
  bannerTimers.clear()
}
function resumeBanners() {
  pauseBanners()
  bannersPaused = false
  for (const banner of banners.value) {
    bannerTimers.set(banner.key, setTimeout(() => dismissBanner(banner.key), 10_000))
  }
}
function clearBanners() {
  pauseBanners()
  banners.value = []
  bannersPaused = false
  bannerHovered = bannerFocused = false
}
function updateBanners(page: NotificationPage) {
  const livePending = new Set((page.pending ?? []).map(item => item.id))
  const read = new Set((page.items ?? []).filter(item => item.read_at).map(item => item.id))
  for (const banner of banners.value) {
    if (banner.type === 'pending' ? !livePending.has(banner.item.id) : read.has(banner.item.id)) dismissBanner(banner.key)
  }
  const candidates: NotificationBanner[] = [
    ...(page.pending ?? []).map(item => ({ key: `pending:${item.id}`, type: 'pending' as const, item })),
    ...(page.items ?? []).map(item => ({ key: `result:${item.id}`, type: 'result' as const, item })),
  ]
  const fresh = candidates.filter(banner => !seenBanners.has(banner.key) &&
    (banner.type === 'pending' || (!banner.item.read_at && Date.parse(banner.item.created_at) >= newestNotificationTime)))
  for (const banner of candidates) seenBanners.add(banner.key)
  for (const item of page.items ?? []) newestNotificationTime = Math.max(newestNotificationTime, Date.parse(item.created_at) || 0)
  // Seed the first successful response without replaying historical notifications.
  if (bannersInitialized && !panelVisible.value && fresh.length) {
    const next = [...fresh, ...banners.value]
      .sort((a, b) => Number(b.type === 'pending') - Number(a.type === 'pending')).slice(0, 3)
    const retained = new Set(next.map(banner => banner.key))
    for (const banner of banners.value) if (!retained.has(banner.key)) dismissBanner(banner.key)
    banners.value = next
    if (!bannersPaused) resumeBanners()
  }
  bannersInitialized = true
}
function openBanner(banner: NotificationBanner) {
  if (busy.value) return
  dismissBanner(banner.key)
  if (banner.type === 'pending') openPending(banner.item)
  else void open(banner.item)
}

function applyCounts(page: NotificationPage) {
  pending.value = page.pending ?? []
  unread.value = page.unread ?? 0
  readCount.value = page.read_count ?? 0
}

async function refresh(reset = false) {
  if (busy.value || (loading.value && !reset) || document.visibilityState === 'hidden') return
  const request = ++version
  loading.value = true
  try {
    const { data } = await listNotifications(20)
    if (request !== version) return
    updateBanners(data)
    applyCounts(data)
    if (reset || !historyExpanded.value || !panelVisible.value) {
      items.value = data.items ?? []
      nextCursor.value = data.next_cursor ?? ''
      historyExpanded.value = false
      hasNew.value = false
    } else {
      // Keep the cursor and reading position while browsing older pages.
      // New arrivals are revealed explicitly, so a busy feed cannot create gaps.
      const known = new Set(items.value.map(item => item.id))
      hasNew.value = (data.items ?? []).some(item => !known.has(item.id))
      const fresh = new Map((data.items ?? []).map(item => [item.id, item]))
      items.value = items.value.map(item => fresh.get(item.id) ?? item)
    }
    loadError.value = ''
  } catch {
    if (request === version) loadError.value = 'refresh'
  } finally {
    if (request === version) loading.value = false
  }
}

async function loadMore() {
  if (!nextCursor.value || loading.value || busy.value) return
  const request = ++version
  loading.value = true
  try {
    const { data } = await listNotifications(20, nextCursor.value)
    if (request !== version) return
    const known = new Set(items.value.map(item => item.id))
    items.value.push(...(data.items ?? []).filter(item => !known.has(item.id)))
    nextCursor.value = data.next_cursor ?? ''
    historyExpanded.value = true
    applyCounts(data)
    loadError.value = ''
  } catch {
    if (request === version) loadError.value = 'more'
  } finally {
    if (request === version) loading.value = false
  }
}

function retry() {
  return loadError.value === 'more' ? loadMore() : refresh(true)
}

const onVisible = () => { if (document.visibilityState === 'visible') void refresh() }
watch(panelVisible, open => {
  if (open) {
    clearBanners()
    void refresh(true)
  }
})
watch(() => [authStore.effectiveTenantId, authStore.user?.id], () => {
  ++version
  items.value = []
  pending.value = []
  unread.value = readCount.value = 0
  nextCursor.value = ''
  historyExpanded.value = hasNew.value = loading.value = busy.value = false
  loadError.value = ''
  panelVisible.value = false
  clearBanners()
  seenBanners.clear()
  bannersInitialized = false
  newestNotificationTime = 0
  if (authStore.user) void refresh(true)
})
onMounted(() => {
  void refresh()
  timer = setInterval(() => { void refresh() }, POLL_MS)
  document.addEventListener('visibilitychange', onVisible)
})
onBeforeUnmount(() => {
  ++version
  clearInterval(timer)
  clearBanners()
  document.removeEventListener('visibilitychange', onVisible)
})

const kindLabel = (kind: string) => {
  if (kind === BRIEF_READY_KIND) return t('espaceIa.briefs.kindLabel')
  const key = `notifications.kinds.${kind.replace('.', '_')}`
  return te(key) ? t(key) : t('notifications.title')
}
const pendingLabel = (kind: string) => t(kind === 'tool_approval' ? 'notifications.awaitingApproval'
  : kind === 'mcp_oauth' ? 'notifications.awaitingAuthorization' : 'notifications.awaitingReply')
const historyIcon = (kind: string) => kind === BRIEF_READY_KIND ? 'sound' : kind === 'automation.succeeded' ? 'check-circle'
  : kind === 'automation.failed' ? 'error-circle' : kind === 'automation.paused' ? 'pause-circle' : 'notification'
const formatTime = (iso: string) => {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'short', timeStyle: 'short' }).format(date)
}
const bannerTime = (iso: string) => {
  const date = new Date(iso)
  return Number.isNaN(date.getTime()) ? '' : new Intl.DateTimeFormat(locale.value, {
    hour: '2-digit', minute: '2-digit',
  }).format(date)
}
const openInvitations = () => { panelVisible.value = false; dialogVisible.value = true }
function navigate(link: string) {
  panelVisible.value = false
  if (link.startsWith('/') && !link.startsWith('//')) void router.push(link)
}
function openPending(item: PendingNotification) { navigate(item.link) }

async function mutate(action: () => Promise<unknown>, onSuccess: () => void, reset = false) {
  if (busy.value) return
  const request = ++version
  busy.value = true
  loading.value = false
  try {
    await action()
    if (request !== version) return
    onSuccess()
  } catch {
    if (request === version) toast.error(t('common.operationFailed'))
  } finally {
    if (request === version) {
      busy.value = false
      await refresh(reset)
    }
  }
}
async function open(item: AppNotification) {
  if (busy.value) return
  navigate(notificationActions(item).open)
  if (!item.read_at) await mutate(() => markNotificationsRead([item.id]), () => {
    item.read_at = new Date().toISOString()
  })
}
// « Lire par l'assistant » : ouvre la conversation du brief et le lit à voix haute. Le clic est le geste qui autorise
// le son ; rien n'est lu sans lui. La notification passe à « lue ».
const assistantStore = useAssistantStore()
const listenLabel = computed(() => assistantStore.displayName
  ? t('espaceIa.briefs.readBy', { name: assistantStore.displayName })
  : t('espaceIa.briefs.readAloud'))
async function listen(item: AppNotification) {
  if (busy.value) return
  const target = briefTarget(item)
  if (!target) return
  void listenToBrief(target, item.title)
  navigate(target.path)
  if (!item.read_at) await mutate(() => markNotificationsRead([item.id]), () => {
    item.read_at = new Date().toISOString()
  })
}
onMounted(() => {
  if (!assistantStore.workspaceConfig) void assistantStore.loadWorkspaceConfig()
})
async function markAllRead() {
  await mutate(() => markNotificationsRead(), () => {
    const now = new Date().toISOString()
    items.value = items.value.map(item => ({ ...item, read_at: item.read_at ?? now }))
    for (const banner of banners.value) if (banner.type === 'result') dismissBanner(banner.key)
  })
}
function confirmClearRead() {
  void confirmDialog({
    title: t('notifications.clearRead'),
    body: t('notifications.clearReadConfirm'),
    confirmText: t('notifications.clearRead'),
    onConfirm: clearRead,
  })
}

async function clearRead() {
  await mutate(clearReadNotifications, () => {
    items.value = items.value.filter(item => !item.read_at)
  }, true)
}
</script>

<style lang="less" scoped>
.notification-banners {
  position: fixed;
  top: max(20px, env(safe-area-inset-top));
  right: max(24px, env(safe-area-inset-right));
  z-index: 5000;
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: min(352px, calc(100vw - 32px));
  max-height: calc(100dvh / var(--app-zoom, 1) - 40px);
  overflow-y: auto;
  padding: 12px;
  margin: -12px;
  pointer-events: none;
  font-family: var(--app-font-family);
}
.notification-banner {
  position: relative;
  flex-shrink: 0;
  border-radius: 14px;
  background: color-mix(in srgb, var(--td-bg-color-container) 94%, transparent);
  backdrop-filter: blur(20px) saturate(140%);
  -webkit-backdrop-filter: blur(20px) saturate(140%);
  color: var(--td-text-color-primary);
  box-shadow: 0 6px 24px rgb(0 0 0 / 9%), 0 1px 3px rgb(0 0 0 / 4%);
  pointer-events: auto;
  button:focus-visible { outline: 2px solid var(--td-brand-color-focus); outline-offset: 2px; }
}
.notification-banner__content {
  display: flex;
  width: 100%;
  padding: 12px 16px 14px;
  border: 0;
  border-radius: inherit;
  background: transparent;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
  &:disabled { cursor: default; }
}
.notification-banner__icon {
  flex-shrink: 0;
  color: var(--td-text-color-secondary);
  &.is-success { color: var(--td-success-color); }
  &.is-error { color: var(--td-error-color); }
  &.is-warning { color: var(--td-warning-color); }
}
.notification-banner__body { display: flex; flex: 1; flex-direction: column; gap: 3px; min-width: 0; }
.notification-banner__meta { display: flex; align-items: center; gap: 5px; padding-right: 20px; margin-bottom: 4px; }
.notification-banner__label { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--td-text-color-secondary); font-size: var(--app-text-xs); line-height: 1.5; }
.notification-banner__time { margin-left: auto; flex-shrink: 0; color: var(--td-text-color-placeholder); font-size: var(--app-text-xs); font-variant-numeric: tabular-nums; }
.is-pending .notification-banner__label { color: var(--td-warning-color); }
.notification-banner__title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 1.5;
}
.notification-banner__summary {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  overflow-wrap: anywhere;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-sm);
  line-height: 1.55;
}
.notification-banner__close {
  position: absolute;
  top: 8px;
  right: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--app-radius-sm);
  background: transparent;
  color: var(--td-text-color-placeholder);
  cursor: pointer;
  &:hover { color: var(--td-text-color-primary); background: var(--td-bg-color-container-hover); }
}
.notification-banner-enter-active,
.notification-banner-leave-active,
.notification-banner-move { transition: opacity var(--app-motion-base) ease, transform var(--app-motion-base) ease; }
.notification-banner-enter-from,
.notification-banner-leave-to { opacity: 0; transform: translateX(16px); }
@media (max-width: 480px) { .notification-banners { top: max(12px, env(safe-area-inset-top)); right: 16px; } }
@media (prefers-reduced-motion: reduce) {
  .notification-banner-enter-active,
  .notification-banner-leave-active,
  .notification-banner-move { transition: none; }
}
.notification-listen {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 32px;
  padding: 0 12px;
  border: 1px solid var(--td-brand-color);
  border-radius: var(--app-radius-pill);
  background: transparent;
  color: var(--td-brand-color);
  font: inherit;
  font-size: var(--app-text-sm);
  font-weight: 600;
  cursor: pointer;
  &:hover:not(:disabled) { background: var(--td-brand-color-light); }
  &:disabled { opacity: 0.6; cursor: default; }
}
.notification-listen--item { margin: 0 0 8px 12px; }
.notification-listen--banner { margin: -4px 16px 12px; }
.gs-notif-row {
  display: flex;
  width: 100%;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 8px;
  border: 0;
  border-radius: calc(var(--radius) - 2px);
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition: background-color 150ms ease;
}
.gs-notif-row:hover { background: var(--accent); }
.gs-notif-row:focus-visible { outline: 2px solid color-mix(in oklab, var(--ring) 50%, transparent); outline-offset: 1px; }
.gs-notif-row:disabled { cursor: default; opacity: .6; }
</style>
