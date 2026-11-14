<template>
  <Transition name="sandbox-panel" :duration="{ enter: 240, leave: 300 }">
    <div v-if="panel?.visible.value" class="gs-ui chat-sandbox-panel-clip">
      <aside
        class="chat-sandbox-panel"
        :class="{ 'is-shifted': shifted, 'is-resizing': resizing }"
        :style="{ width: `${panel?.width.value ?? 420}px`, '--references-shift': `${shiftWidth}px` }"
        role="complementary"
        :aria-label="t('chat.sandbox.panelTitle')"
      >
      <!-- 左缘拖拽把手：按住向左/右拖动调整面板宽度。 -->
      <PanelResizeHandle edge="left" :label="t('knowledgeStages.resizeDrawer')"
        :value="panel.width.value" :min="SANDBOX_PANEL_MIN_WIDTH" :max="SANDBOX_PANEL_MAX_WIDTH"
        @start="startResize" @resize="resizePanel" @end="resizing = false" />
      <div class="chat-sandbox-panel__tabs">
        <Tabs class="min-w-0 flex-1 gap-0" :model-value="panel?.activeTab.value"
          @update:model-value="(id) => panel?.open(id as SandboxPanelTab)">
          <TabsList class="h-auto w-auto justify-start gap-1 overflow-x-auto rounded-none bg-transparent p-0">
            <TabsTrigger
              v-for="tab in tabs"
              :key="tab.id"
              :value="tab.id"
              class="h-7 flex-none gap-1.5 rounded-sm border-0 px-2 font-normal text-muted-foreground shadow-none hover:bg-accent hover:text-foreground data-[state=active]:bg-muted data-[state=active]:font-medium data-[state=active]:text-foreground data-[state=active]:shadow-none dark:data-[state=active]:border-transparent dark:data-[state=active]:bg-muted"
            >
              <AppIcon :name="tab.icon" :size="16" />
              <span>{{ tab.label }}</span>
              <span
                v-if="tab.id === 'artifacts' && artifacts.length"
                class="chat-sandbox-panel__tab-count"
                aria-hidden="true"
              >{{ artifacts.length }}</span>
            </TabsTrigger>
          </TabsList>
        </Tabs>
        <Button
          variant="secondary"
          size="icon-sm"
          class="size-7 shrink-0 text-muted-foreground hover:text-foreground"
          :aria-label="t('common.close')"
          @click="panel?.close()"
        >
          <AppIcon name="close" :size="16" />
        </Button>
      </div>

      <div
        class="chat-sandbox-panel__body"
        :class="{ 'is-flush': panel?.activeTab.value === 'artifacts' }"
      >
        <ChatArtifactsPanel
          v-show="panel?.activeTab.value === 'artifacts'"
          class="chat-sandbox-panel__artifacts"
          :session-id="sessionId"
          :items="artifacts"
          :collecting="artifactsCollecting"
          :active="panel?.activeTab.value === 'artifacts'"
          @deleted="emit('artifactDeleted', $event)"
        />

      </div>
    </aside>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  useChatSandboxPanel,
  SANDBOX_PANEL_MIN_WIDTH,
  SANDBOX_PANEL_MAX_WIDTH,
  type SandboxPanelTab,
} from '@/composables/useChatSandboxPanel'
import ChatArtifactsPanel from '@/views/chat/components/ChatArtifactsPanel.vue'
import PanelResizeHandle from '@/components/PanelResizeHandle.vue'
import type { SessionArtifactItem } from '@/utils/sessionArtifacts'

const props = withDefaults(
  defineProps<{
    sessionId: string
    /** 参考来源面板同开时整体左移，避免两块 fixed 面板重叠。 */
    shifted?: boolean
    /** 参考来源面板当前宽度（查看原文时会变宽），左移的距离。 */
    shiftWidth?: number
    artifacts?: SessionArtifactItem[]
    artifactsCollecting?: boolean
  }>(),
  {
    artifacts: () => [],
    artifactsCollecting: false,
    shiftWidth: 420,
  },
)

// The artifact list is owned by the chat view (a computed over the loaded
// history), so a delete inside the panel has to travel back up to it.
const emit = defineEmits<{ (e: 'artifactDeleted', payload: { messageId: string; index: number }): void }>()

const { t } = useI18n()
const panel = useChatSandboxPanel()

// Le bac à sable est retiré : il ne reste que l'onglet des fichiers produits.
const tabs = computed(() => {
  const list: Array<{ id: SandboxPanelTab; icon: string; label: string }> = [
    { id: 'artifacts', icon: 'folder', label: t('chat.sandbox.tabArtifacts') },
  ]
  return list
})

watch(
  () => props.sessionId,
  () => {
    panel?.clearArtifactFocus()
  },
)

// --- 左缘拖拽调宽 -------------------------------------------------------
const resizing = ref(false)
let resizeStartWidth = 0
function startResize() {
  if (!panel) return
  resizeStartWidth = panel.width.value
  resizing.value = true
}
function resizePanel(delta: number) {
  panel?.setWidth(resizeStartWidth - delta)
}

</script>

<style scoped lang="less">
.chat-sandbox-panel-clip {
  position: fixed;
  // Stops at a docked assistant panel.
  inset: 0 var(--assistant-dock-width, 0px) 0 0;
  z-index: 1201;
  overflow: hidden;
  pointer-events: none;
}

.chat-sandbox-panel {
  pointer-events: auto;
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  width: min(420px, 100vw);
  max-width: 100vw;
  display: flex;
  flex-direction: column;
  background: var(--td-bg-color-container);
  border-left: 1px solid var(--td-component-stroke);
  box-shadow: -8px 0 24px rgba(0, 0, 0, 0.06);

  &.is-shifted {
    @media (min-width: 1400px) {
      right: var(--references-shift, 420px);
    }
  }

  // 拖拽调宽期间关闭过渡与文本选择，保证跟手。
  &.is-resizing {
    transition: none;
    user-select: none;

    .chat-sandbox-panel__body,
    .chat-sandbox-panel__tabs {
      pointer-events: none;
    }
  }
}

.chat-sandbox-panel__tabs {
  display: flex;
  align-items: center;
  gap: 8px;
  height: var(--app-chat-header-height);
  box-sizing: border-box;
  padding: 0 12px;
  border-bottom: 1px solid var(--td-component-stroke);
  flex-shrink: 0;
}

.chat-sandbox-panel__tab-count {
  min-width: 16px;
  height: 16px;
  padding: 0 5px;
  border-radius: var(--app-radius-md);
  background: color-mix(in srgb, var(--foreground) 8%, transparent);
  color: var(--muted-foreground);
  font-size: var(--app-text-xs);
  line-height: 16px;
  text-align: center;
  font-variant-numeric: tabular-nums;
}

.chat-sandbox-panel__body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  padding: 8px;

  &.is-flush {
    padding: 0;
  }
}

.chat-sandbox-panel__artifacts {
  flex: 1;
  min-height: 0;
  min-width: 0;
}

.sandbox-panel-enter-active .chat-sandbox-panel {
  transition:
    transform 0.24s cubic-bezier(0.22, 0.61, 0.36, 1),
    opacity 0.24s cubic-bezier(0.22, 0.61, 0.36, 1);
}

.sandbox-panel-leave-active .chat-sandbox-panel {
  transition:
    transform 0.3s cubic-bezier(0.22, 0.61, 0.36, 1),
    opacity 0.3s cubic-bezier(0.22, 0.61, 0.36, 1);
}

.sandbox-panel-enter-from .chat-sandbox-panel,
.sandbox-panel-leave-to .chat-sandbox-panel {
  transform: translateX(100%);
  opacity: 0.6;
}
</style>
