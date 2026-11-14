<template>
  <div :class="[
    'submenu_item',
    !batchMode && activePath === item.path ? 'submenu_item_active' : '',
    batchMode && selectedIds.includes(item.id) ? 'submenu_item_selected' : '',
    batchMode ? 'submenu_item_batch' : '',
    menuOpen ? 'submenu_item--menu-open' : '',
    showUnread ? 'submenu_item--unread' : '',
  ]" @mouseenter="emit('hover-in')" @mouseleave="emit('hover-out')"
    @click="batchMode ? emit('toggle-select') : emit('navigate')">
    <Checkbox v-if="batchMode" class="batch-checkbox" :model-value="selectedIds.includes(item.id)" @click.stop
      @update:model-value="emit('toggle-select')" />
    <form v-if="titleEditing" class="session-title-edit" @submit.prevent="submitTitleEdit" @click.stop>
      <Input ref="titleInputRef" v-model="titleDraft"
        class="h-[26px] rounded-[5px] border-primary bg-background px-2 text-sm shadow-none ring-2 ring-primary/20 focus-visible:ring-2 focus-visible:ring-primary/20 md:text-sm"
        :maxlength="SESSION_TITLE_MAX_LENGTH" @keydown.esc.prevent="cancelTitleEdit" @blur="submitTitleEdit" />
    </form>
    <span v-else class="submenu_title" :class="batchMode ? 'submenu_title--batch' : ''" :title="item.title">
      <AppIcon v-if="item.is_pinned" name="pin" class="submenu_pin_icon" />
      <span ref="titleTextRef" class="submenu_title-text">{{ item.title }}</span>
      <span v-if="apiOwnerTag" class="session-owner-tag" :class="`session-owner-tag--${apiOwnerTag.kind}`"
        :title="apiOwnerTag.full">{{ apiOwnerTag.label }}</span>
    </span>
    <div v-if="!batchMode || hasBadge" class="session-row-menu-wrap"
      :class="{ 'session-row-menu-wrap--badge': hasBadge }" @click.stop>
      <span v-if="running" class="session-row-badge session-running-indicator" role="status"
        :aria-label="t('menu.sessionInProgress')" :title="t('menu.sessionInProgress')">
        <span class="session-running-indicator__spinner" aria-hidden="true" />
      </span>
      <span v-else-if="showUnread" class="session-row-badge session-unread-indicator" role="status"
        :aria-label="t('menu.sessionUnread')" :title="t('menu.sessionUnread')">
        <span class="session-unread-indicator__dot" aria-hidden="true" />
      </span>
      <span v-else-if="item.parent_session_id" class="session-row-badge session-fork-indicator" role="img" :aria-label="t('chat.forkedFrom')">
        <AppIcon name="git-branch" class="submenu_fork_icon" />
      </span>
      <Popover v-if="!batchMode" v-model:open="menuOpen" @update:open="onMenuVisibleChange">
        <PopoverTrigger as-child>
        <!-- « menu-more-wrap » reste comme repère : les règles de survol plus bas l'affichent ou le masquent. -->
        <Button variant="ghost" size="icon-xs" class="menu-more-wrap size-6 rounded-[5px] text-inherit [&_svg:not([class*='size-'])]:size-3.5"
          :aria-label="t('chatHeader.moreActions')" aria-haspopup="menu" :aria-expanded="menuOpen" @click.stop>
          <AppIcon name="ellipsis" class="menu-more" />
        </Button>
        </PopoverTrigger>
        <PopoverContent side="bottom" align="end" :class="menuOverlayClass">
          <div class="card-menu" @click.stop>
            <template v-if="menuMode === 'menu'">
              <template v-for="(option, index) in menuOptions" :key="option.value">
                <Separator v-if="shouldShowDividerBefore(option.value, index)" class="mx-1.5 my-0.5 w-auto" />
                <Button variant="ghost" size="sm"
                  class="h-8 w-full justify-start gap-2 rounded-sm px-2.5 text-sm font-normal"
                  :class="{ 'text-destructive hover:text-destructive': option.theme === 'error' }"
                  @click="handleMenuClick(option)">
                  <component :is="option.prefixIcon" v-if="option.prefixIcon" class="icon" />
                  <span>{{ option.content }}</span>
                </Button>
              </template>
            </template>

            <div v-else class="session-action-confirm">
              <div class="session-action-confirm__title">
                {{ menuMode === 'clear' ? t('chatHeader.clearConfirmTitle') : t('chatHeader.deleteConfirmTitle') }}
              </div>
              <div class="session-action-confirm__body">
                {{ menuMode === 'clear' ? t('chatHeader.clearConfirmBody') : t('chatHeader.deleteConfirmBody') }}
              </div>
              <div class="session-action-confirm__footer">
                <Button variant="outline" size="sm" class="min-w-[60px]" @click="backToMenu">
                  {{ t('common.cancel') }}
                </Button>
                <Button variant="destructive" size="sm" class="min-w-[60px]" @click="confirmDangerAction">
                  {{ menuMode === 'clear' ? t('common.clear') : t('common.delete') }}
                </Button>
              </div>
            </div>
          </div>
        </PopoverContent>
      </Popover>
    </div>
  </div>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Separator } from '@/components/ui/separator'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { normalizeSessionTitleDraft, SESSION_TITLE_MAX_LENGTH } from './sessionTitleEdit'
import { useSessionTitleMotion } from '@/composables/useSessionTitleMotion'

interface SessionMenuOption {
  content: string
  value: string
  theme?: 'default' | 'success' | 'warning' | 'error' | 'primary'
  prefixIcon?: any
}

type MenuMode = 'menu' | 'clear' | 'delete'

const props = defineProps<{
  item: { id: string; path: string; title: string; is_pinned?: boolean; user_id?: string; parent_session_id?: string }
  batchMode: boolean
  activePath: string
  selectedIds: string[]
  menuOptions: SessionMenuOption[]
  running?: boolean
  unread?: boolean
  /** 渠道文件夹下的会话（样式与聊天区会话共用文案列对齐） */
  nested?: boolean
}>()

const emit = defineEmits<{
  (e: 'navigate'): void
  (e: 'toggle-select'): void
  (e: 'menu-click', data: { value: string }): void
  (e: 'rename-submit', data: { title: string }): void
  (e: 'hover-in'): void
  (e: 'hover-out'): void
}>()

const { t } = useI18n()

const menuOpen = ref(false)
const menuMode = ref<MenuMode>('menu')
const titleEditing = ref(false)
const titleDraft = ref('')
const titleInputRef = ref<InstanceType<typeof Input> | null>(null)
const titleTextRef = ref<HTMLElement | null>(null)
useSessionTitleMotion(titleTextRef, () => props.item.id, () => props.item.title)

const showUnread = computed(() => Boolean(props.unread) && !props.running && props.activePath !== props.item.path)
const hasBadge = computed(() => Boolean(props.running || showUnread.value || props.item.parent_session_id))

const menuOverlayClass = computed(() => (
  menuMode.value === 'menu'
    ? 'card-more session-action-menu-popup w-auto min-w-[148px] rounded-lg p-1'
    : 'card-more session-action-menu-popup is-confirm w-[260px] rounded-lg p-3'
))

/**
 * API/渠道会话的 owner 是合成主体（api_external_user:<tenant>:<EMP_ID> /
 * api_tenant_key:<tenant>:<keyID>），不是真实账号。为方便管理员稽核"这条是谁的"，
 * 在标题旁渲染一个小徽标：外部员工会话取 sub（可读标识），平台 key 会话标 generic。
 * 普通账号会话（user_id 为空或为真实用户 UUID）不显示。
 */
interface ApiOwnerTag { kind: 'user' | 'key'; label: string; full: string }
const API_EXTERNAL_USER_PREFIX = 'api_external_user:'
const API_TENANT_KEY_PREFIX = 'api_tenant_key:'

const apiOwnerTag = computed<ApiOwnerTag | null>(() => {
  const uid = props.item.user_id || ''
  if (uid.startsWith(API_EXTERNAL_USER_PREFIX)) {
    const tail = uid.slice(API_EXTERNAL_USER_PREFIX.length)
    const segments = tail.split(':').filter(Boolean)
    const label = segments.length ? segments[segments.length - 1] : tail
    return label ? { kind: 'user', label, full: uid } : null
  }
  if (uid.startsWith(API_TENANT_KEY_PREFIX)) {
    return { kind: 'key', label: 'API', full: uid }
  }
  return null
})

const onMenuVisibleChange = (visible: boolean): void => {
  if (!visible) menuMode.value = 'menu'
}

const backToMenu = (): void => {
  menuMode.value = 'menu'
}

const shouldShowDividerBefore = (value: string, index: number): boolean => {
  if (index === 0) return false
  return value === 'clearMessages'
}

const startTitleEdit = (): void => {
  menuOpen.value = false
  menuMode.value = 'menu'
  titleDraft.value = props.item.title || ''
  titleEditing.value = true
  nextTick(() => {
    // Input shadcn : l'élément <input> est la racine du composant.
    const input = titleInputRef.value?.$el as HTMLInputElement | undefined
    input?.focus()
    input?.select()
  })
}

const cancelTitleEdit = (): void => {
  titleEditing.value = false
  titleDraft.value = ''
}

const submitTitleEdit = (): void => {
  // Enter 会先触发 form submit，随后 input blur 再进一次；必须同步退出编辑态防重入。
  if (!titleEditing.value) return
  const nextTitle = normalizeSessionTitleDraft(titleDraft.value)
  const currentTitle = normalizeSessionTitleDraft(props.item.title || '')
  titleEditing.value = false
  titleDraft.value = ''
  if (!nextTitle || nextTitle === currentTitle) return
  emit('rename-submit', { title: nextTitle })
}

const handleMenuClick = (option: SessionMenuOption): void => {
  if (option.value === 'rename') {
    startTitleEdit()
    return
  }
  if (option.value === 'clearMessages') {
    menuMode.value = 'clear'
    return
  }
  if (option.value === 'delete') {
    menuMode.value = 'delete'
    return
  }
  menuOpen.value = false
  menuMode.value = 'menu'
  emit('menu-click', { value: option.value })
}

const confirmDangerAction = (): void => {
  const value = menuMode.value === 'clear' ? 'clearMessages' : 'delete'
  menuOpen.value = false
  menuMode.value = 'menu'
  emit('menu-click', { value })
}
</script>

<style scoped lang="less">
.submenu_item {
  position: relative;
}

.session-running-indicator {
  color: var(--td-brand-color);
}

.session-running-indicator__spinner {
  display: block;
  box-sizing: border-box;
  width: 12px;
  height: 12px;
  border: 1.5px solid var(--td-component-stroke);
  border-top-color: currentColor;
  border-radius: 50%;
  animation: wk-spin 0.8s linear infinite;
}

@media (prefers-reduced-motion: reduce) {
  .session-running-indicator__spinner {
    animation: none;
  }
}

.session-unread-indicator__dot {
  display: block;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--td-brand-color);
}

.submenu_item--unread .submenu_title-text {
  font-weight: 500;
}

.session-row-menu-wrap {
  position: relative;
  flex: 0 0 0;
  width: 0;
  min-width: 0;
  opacity: 0;
  pointer-events: none;
}

// A status badge (running / unread / fork) and the "more" button share one
// 24px slot, so hovering swaps them in place instead of reflowing the title.
.session-row-menu-wrap--badge {
  flex-basis: 24px;
  width: 24px;
  height: 24px;
  opacity: 1;
  pointer-events: auto;

  .menu-more-wrap { opacity: 0; }
}

.submenu_item_batch .session-row-menu-wrap--badge { pointer-events: none; }

.session-row-badge {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  pointer-events: none;
  transition: opacity var(--app-motion-base) ease;
}

.session-fork-indicator .submenu_fork_icon { font-size: var(--app-text-sm); }

.submenu_item:hover,
.submenu_item:focus-within,
.submenu_item--menu-open {
  .session-row-menu-wrap {
    flex-basis: 24px;
    width: 24px;
    opacity: 1;
    pointer-events: auto;
  }
}

.submenu_item:not(.submenu_item_batch) {
  &:hover, &:focus-within, &.submenu_item--menu-open {
    .session-row-menu-wrap--badge .menu-more-wrap { opacity: 1; }
  }
}

@media (hover: hover) {
  .submenu_item:not(.submenu_item_batch) {
    &:hover, &:focus-within, &.submenu_item--menu-open {
      .session-row-badge { opacity: 0; }
    }
  }
}

@media (hover: none) {
  .session-row-menu-wrap {
    flex-basis: 24px;
    width: 24px;
    opacity: 1;
    pointer-events: auto;
  }
  .submenu_item:not(.submenu_item_batch) {
    .session-fork-indicator { display: none; }
    .session-row-menu-wrap--badge .menu-more-wrap { opacity: 1; }
  }
  // The "more" button never hides on touch, so the badge sits beside it.
  .session-row-menu-wrap--badge {
    display: flex;
    align-items: center;
    flex-basis: auto;
    width: auto;
  }
  .session-row-badge:not(.session-fork-indicator) {
    position: static;
    flex: 0 0 16px;
    height: 24px;
  }
}

.session-title-edit {
  flex: 1 1 auto;
  min-width: 0;
}

// 合成 owner（api_external_user / api_tenant_key）会话的"提问人"徽标。
// 父级 .submenu_title 是 flex，故必须 flex:0 0 auto，标题省略号只压缩标题文本。
.session-owner-tag {
  flex: 0 0 auto;
  margin-left: 8px;
  max-width: 108px;
  height: 16px;
  padding: 0 6px;
  box-sizing: border-box;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-size: var(--app-text-xs);
  line-height: 15px;
  font-weight: 400;
  border-radius: var(--app-radius-xs);

  &--user {
    color: var(--td-brand-color);
    background: var(--td-brand-color-light);
    border: 0.5px solid var(--td-brand-color-light-active);
  }

  &--key {
    color: var(--td-text-color-secondary);
    background: var(--td-bg-color-container-hover);
    border: 0.5px solid var(--td-component-stroke);
  }
}
</style>

<style lang="less">
.card-more.session-action-menu-popup {
  z-index: 3000 !important;
}

.session-action-confirm {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 236px;
}

.session-action-confirm__title {
  margin: 0;
  color: var(--td-text-color-primary);
  font-size: var(--app-text-base);
  font-weight: 600;
  line-height: 20px;
}

.session-action-confirm__body {
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-base);
  line-height: 1.5;
  word-break: break-word;
}

.session-action-confirm__footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 2px;
}
</style>
