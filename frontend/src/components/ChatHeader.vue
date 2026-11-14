<template>
  <header class="chat-header gs-ui">
    <form
      v-if="titleEditing"
      class="chat-header__edit"
      @submit.prevent="submitTitleEdit"
      @click.stop
    >
      <Input
        ref="titleInputRef"
        v-model="titleDraft"
        class="h-7 rounded-[5px] border-primary bg-background px-2 text-sm shadow-none ring-2 ring-primary/20 focus-visible:ring-2 focus-visible:ring-primary/20 disabled:opacity-70 md:text-sm"
        :maxlength="SESSION_TITLE_MAX_LENGTH"
        :disabled="busyAction === 'rename'"
        :placeholder="t('chatHeader.renamePlaceholder')"
        @keydown.esc.prevent="cancelTitleEdit"
        @blur="submitTitleEdit"
      />
    </form>
    <h1
      v-else
      class="chat-header__title"
      :title="displayTitle"
      @dblclick="startTitleEdit"
    >
      <AppIcon v-if="session?.is_pinned" name="pin" size="12px" class="chat-header__pin" />
      <span ref="titleTextRef" class="chat-header__title-text">{{ displayTitle }}</span>
    </h1>
    <router-link
      v-if="!titleEditing && automation"
      class="chat-header__automation"
      :to="`/platform/automations/${encodeURIComponent(automation.id)}`"
      :title="t('chatHeader.automationOpen', { name: automation.name })"
    >
      <AppIcon name="time" size="12px" />
      <span>{{ automation.name }}</span>
    </router-link>
    <span
      v-else-if="!titleEditing && session?.kind === 'automation'"
      class="chat-header__automation"
    >
      <AppIcon name="time" size="12px" />
      <span>{{ t('chatHeader.automationTask') }}</span>
    </span>
    <span
      v-if="!titleEditing && workspaceLabel"
      class="chat-header__workspace min-w-0 max-w-[140px] flex-[0_1_auto] truncate px-1.5 text-xs leading-5 font-normal text-muted-foreground"
      :title="workspaceLabel"
    >{{ workspaceLabel }}</span>
    <Popover v-if="!titleEditing" v-model:open="menuVisible" @update:open="onMenuVisibleChange">
      <PopoverTrigger as-child>
        <Button
          variant="ghost"
          size="icon-xs"
          class="size-6 flex-none rounded-[5px] text-muted-foreground hover:text-foreground disabled:opacity-45"
          :class="{ 'cursor-wait': Boolean(busyAction) }"
          :disabled="!session || Boolean(busyAction)"
          :aria-label="t('chatHeader.moreActions')"
          @click.stop
        >
          <AppIcon v-if="busyAction" name="loading" size="14px" class="chat-header__menu-loading" />
          <AppIcon v-else name="ellipsis" size="16px" />
        </Button>
      </PopoverTrigger>
      <PopoverContent side="bottom" align="start" :class="menuOverlayClass">
        <div class="card-menu" @click.stop>
          <template v-if="menuMode === 'menu'">
            <Button variant="ghost" size="sm" class="h-8 w-full justify-start gap-2 rounded-sm px-2.5 text-sm font-normal" @click="onMenuAction('rename')">
              <AppIcon class="icon" name="edit-1" />
              <span>{{ t('menu.renameSession') }}</span>
            </Button>
            <Button variant="ghost" size="sm" class="h-8 w-full justify-start gap-2 rounded-sm px-2.5 text-sm font-normal" @click="enterGrantsMode">
              <AppIcon class="icon" name="lock-on" />
              <span>{{ t('chatHeader.grants.menu') }}</span>
            </Button>
            <Button variant="ghost" size="sm" class="h-8 w-full justify-start gap-2 rounded-sm px-2.5 text-sm font-normal" @click="onMenuAction('copyMarkdown')">
              <AppIcon class="icon" name="file-copy" />
              <span>{{ t('chatHeader.copyMarkdown') }}</span>
            </Button>
            <Button variant="ghost" size="sm" class="h-8 w-full justify-start gap-2 rounded-sm px-2.5 text-sm font-normal text-destructive hover:text-destructive" @click="enterConfirmMode('delete')">
              <AppIcon class="icon" name="delete" />
              <span>{{ t('chatHeader.deleteSession') }}</span>
            </Button>
          </template>

          <div v-else-if="menuMode === 'grants'" class="chat-header-confirm">
            <div class="chat-header-confirm__title">{{ t('chatHeader.grants.menu') }}</div>
            <div class="chat-header-confirm__body">{{ t('chatHeader.grants.description') }}</div>
            <Spinner v-if="grantsLoading" />
            <div v-else-if="!grants.length" class="chat-header-grants__empty">{{ t('chatHeader.grants.empty') }}</div>
            <ul v-else class="chat-header-grants">
              <li v-for="grant in grants" :key="grant.id" class="chat-header-grants__item">
                <span class="chat-header-grants__label" :title="grant.label">{{ grant.label }}</span>
                <Button variant="outline" size="sm" class="min-w-[60px]" :disabled="revokingId === grant.id"
                  @click="revokeGrant(grant)">
                  {{ t('chatHeader.grants.revoke') }}
                </Button>
              </li>
            </ul>
            <div class="chat-header-confirm__footer">
              <Button variant="outline" size="sm" class="min-w-[60px]" @click="backToMenu">
                {{ t('common.back') }}
              </Button>
            </div>
          </div>

          <div v-else class="chat-header-confirm">
            <div class="chat-header-confirm__title">
              {{ t('chatHeader.deleteConfirmTitle') }}
            </div>
            <div class="chat-header-confirm__body">
              {{ t('chatHeader.deleteConfirmBody') }}
            </div>
            <div class="chat-header-confirm__footer">
              <Button variant="outline" size="sm" class="min-w-[60px]" :disabled="Boolean(busyAction)" @click="backToMenu">
                {{ t('common.cancel') }}
              </Button>
              <Button
                variant="destructive"
                size="sm"
                class="min-w-[60px]"
                :disabled="Boolean(busyAction)"
                @click="submitDeleteSession()"
              >
                {{ t('common.delete') }}
              </Button>
            </div>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  </header>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Spinner } from '@/components/ui/spinner'
import { toast } from 'vue-sonner'
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { copyToClipboard } from '@/utils/clipboard'
import { getMessageList } from '@/api/chat'
import { getAutomationBySession } from '@/api/automation'
import { listAgentGrants, revokeAgentGrant, type AgentGrant } from '@/api/mcp-service'
import {
  removeSession,
  renameSession,
} from './sessionMutations'
import { normalizeSessionTitleDraft, SESSION_TITLE_MAX_LENGTH } from './sessionTitleEdit'
import { buildSessionMarkdown, collectAllSessionMessages } from '@/utils/sessionMarkdown'
import { useSessionTitleMotion } from '@/composables/useSessionTitleMotion'
import { useDeploymentCapabilitiesStore } from '@/stores/deploymentCapabilities'
import { hostWorkspaceHeaderText, shouldRenderHostProjectSettings } from '@/utils/hostWorkspace'

interface ChatHeaderSession {
  id: string
  title?: string
  description?: string
  kind?: string
  tenant_id?: number | string
  is_pinned?: boolean
  host_workspace_dir?: string
}

type MenuMode = 'menu' | 'delete' | 'grants'

const props = defineProps<{
  session: ChatHeaderSession | null
}>()

const { t } = useI18n()
const deploymentCapabilities = useDeploymentCapabilitiesStore()
const busyAction = ref('')
const menuVisible = ref(false)
const menuMode = ref<MenuMode>('menu')
const titleEditing = ref(false)
const titleDraft = ref('')
const titleInputRef = ref<InstanceType<typeof Input> | null>(null)

const displayTitle = computed(() => props.session?.title?.trim() || t('menu.newSession'))
const automation = ref<{ id: string; name: string } | null>(null)

watch(() => [props.session?.id, props.session?.kind] as const, async ([id, kind]) => {
  automation.value = null
  if (!id || kind !== 'automation') return
  try {
    const res = await getAutomationBySession(id)
    if (props.session?.id === id && res.data?.id) {
      automation.value = { id: res.data.id, name: res.data.name }
    }
  } catch {
    // The badge stays, without a link, when the automation is gone.
  }
}, { immediate: true })
const titleTextRef = ref<HTMLElement | null>(null)
useSessionTitleMotion(titleTextRef, () => props.session?.id, () => displayTitle.value)
const workspaceLabel = computed(() => {
  if (!props.session) return ''
  if (!shouldRenderHostProjectSettings(deploymentCapabilities.isSupported('settings.sandbox.host'))) {
    return ''
  }
  return hostWorkspaceHeaderText(props.session.host_workspace_dir, t('chatHeader.temporaryWorkspace'))
})
const menuOverlayClass = computed(() => (
  menuMode.value === 'menu'
    ? 'gs-ui card-more chat-header-menu-popup w-auto min-w-[148px] rounded-lg p-1'
    : 'gs-ui card-more chat-header-menu-popup is-confirm w-[260px] rounded-lg p-3'
))

function onMenuVisibleChange(visible: boolean): void {
  if (!visible) menuMode.value = 'menu'
}

function enterConfirmMode(mode: 'delete'): void {
  menuMode.value = mode
}

const grants = ref<AgentGrant[]>([])
const grantsLoading = ref(false)
const revokingId = ref('')

async function enterGrantsMode(): Promise<void> {
  const session = props.session
  if (!session) return
  menuMode.value = 'grants'
  grants.value = []
  grantsLoading.value = true
  try {
    grants.value = await listAgentGrants(session.id)
  } catch {
    toast.error(t('chatHeader.grants.loadFailed'))
  } finally {
    grantsLoading.value = false
  }
}

async function revokeGrant(grant: AgentGrant): Promise<void> {
  if (revokingId.value) return
  revokingId.value = grant.id
  try {
    await revokeAgentGrant(grant.id)
    grants.value = grants.value.filter((g) => g.id !== grant.id)
    toast.success(t('chatHeader.grants.revoked'))
  } catch {
    toast.error(t('chatHeader.grants.revokeFailed'))
  } finally {
    revokingId.value = ''
  }
}

function backToMenu(): void {
  if (busyAction.value) return
  menuMode.value = 'menu'
}

function onMenuAction(value: string): void {
  if (value === 'rename') {
    menuVisible.value = false
    startTitleEdit()
    return
  }
  menuVisible.value = false
  if (value === 'copyMarkdown') void copyMarkdown()
}

async function copyText(text: string): Promise<void> {
  const ok = await copyToClipboard(text)
  if (!ok) throw new Error('clipboard unavailable')
}

function startTitleEdit(): void {
  if (!props.session || busyAction.value) return
  menuVisible.value = false
  titleDraft.value = props.session.title || ''
  titleEditing.value = true
  nextTick(() => {
    // Input shadcn : l'élément <input> est la racine du composant.
    const input = titleInputRef.value?.$el as HTMLInputElement | undefined
    input?.focus()
    input?.select()
  })
}

function cancelTitleEdit(): void {
  titleEditing.value = false
  titleDraft.value = ''
}

async function submitTitleEdit(): Promise<void> {
  // Enter 会先触发 form submit，随后 input blur 再进一次；必须同步退出编辑态防重入。
  if (!titleEditing.value || busyAction.value) return
  const session = props.session
  if (!session) {
    cancelTitleEdit()
    return
  }

  const title = normalizeSessionTitleDraft(titleDraft.value)
  const currentTitle = normalizeSessionTitleDraft(session.title || '')
  titleEditing.value = false
  titleDraft.value = ''
  if (!title || title === currentTitle) return

  busyAction.value = 'rename'
  try {
    await renameSession(session.id, title, session.description || '')
    toast.success(t('menu.renameSessionSuccess'))
  } catch {
    toast.error(t('menu.renameSessionFailed'))
  } finally {
    busyAction.value = ''
  }
}

async function copyMarkdown(): Promise<void> {
  const session = props.session
  if (!session || busyAction.value) return
  busyAction.value = 'markdown'
  try {
    const messages = await collectAllSessionMessages(async (beforeTime, limit) => {
      const response: any = await getMessageList({
        session_id: session.id,
        created_at: beforeTime,
        limit,
      })
      if (!response?.success || !Array.isArray(response.data)) {
        throw new Error(response?.message || 'failed to load session messages')
      }
      return response.data
    })
    const markdown = buildSessionMarkdown({
      sessionId: session.id,
      title: session.title || t('menu.newSession'),
      messages,
      labels: {
        sessionId: t('chatHeader.markdown.sessionId'),
        exportedAt: t('chatHeader.markdown.exportedAt'),
        user: t('chatHeader.markdown.user'),
        assistant: t('chatHeader.markdown.assistant'),
        attachments: t('chatHeader.markdown.attachments'),
        references: t('chatHeader.markdown.references'),
      },
    })
    await copyText(markdown)
    toast.success(t('chatHeader.markdownCopied'))
  } catch {
    toast.error(t('chatHeader.markdownCopyFailed'))
  } finally {
    busyAction.value = ''
  }
}

async function submitDeleteSession(): Promise<void> {
  const session = props.session
  if (!session || busyAction.value) return
  busyAction.value = 'delete'
  try {
    await removeSession(session.id)
    menuVisible.value = false
    menuMode.value = 'menu'
    toast.success(t('chatHeader.deleteSuccess'))
  } catch {
    toast.error(t('chat.deleteSessionFailed'))
  } finally {
    busyAction.value = ''
  }
}

</script>

<style scoped lang="less">
.chat-header {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  max-width: min(520px, calc(100% - 36px));
  min-width: 0;
  box-sizing: border-box;
}

.chat-header__edit {
  flex: 1 1 auto;
  min-width: 0;
  width: 240px;
  max-width: 100%;
}

.chat-header__title {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  margin: 0;
  padding: 0;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-base);
  font-weight: 500;
  line-height: 20px;
  cursor: default;
}

.chat-header__title-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chat-header__automation {
  display: inline-flex;
  flex: 0 1 auto;
  align-items: center;
  gap: 4px;
  min-width: 0;
  max-width: 160px;
  margin-left: 6px;
  padding: 0 8px;
  height: 22px;
  border-radius: var(--app-radius-sm);
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-xs);
  line-height: 22px;
  text-decoration: none;
  white-space: nowrap;

  span {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  &:hover {
    color: var(--td-brand-color);
    background: var(--td-bg-color-secondarycontainer-hover);
  }
}

.chat-header__pin {
  flex: 0 0 auto;
  color: var(--td-text-color-placeholder);
}

.chat-header__menu-loading {
  animation: wk-spin 0.8s linear infinite;
}

</style>

<style lang="less">
.chat-header-confirm {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 236px;
}

.chat-header-confirm__title {
  margin: 0;
  color: var(--td-text-color-primary);
  font-size: var(--app-text-base);
  font-weight: 600;
  line-height: 20px;
}

.chat-header-confirm__body {
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-base);
  line-height: 1.5;
  word-break: break-word;
}

.chat-header-grants {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 240px;
  margin: 0;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}

.chat-header-grants__item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.chat-header-grants__label {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  color: var(--td-text-color-primary);
  font-size: var(--app-text-sm);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chat-header-grants__empty {
  color: var(--td-text-color-placeholder);
  font-size: var(--app-text-sm);
}

.chat-header-confirm__footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 2px;
}
</style>
