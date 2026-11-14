<template>
  <div class="sandbox-desktop relative size-full overflow-hidden bg-muted">
    <div ref="screenRef" class="sandbox-desktop__screen size-full"
         @mousedown="onUserActivity" @keydown="onUserActivity" />

    <div v-if="status !== 'connected'" class="sandbox-desktop__overlay absolute inset-0 flex items-center justify-center bg-background/95">
      <div class="sandbox-desktop__overlay-card flex max-w-[320px] flex-col items-center gap-3 p-6 text-center text-muted-foreground">
        <Loader2 v-if="status === 'starting'" class="size-6 animate-spin" aria-hidden="true" />
        <CircleAlert v-else-if="status === 'unsupported'" class="size-7" aria-hidden="true" />
        <Info v-else-if="status === 'busy' || status === 'rebuilt'" class="size-7" aria-hidden="true" />
        <Clock v-else-if="status === 'paused' || (status === 'idle' && hasConnected)" class="size-7" aria-hidden="true" />
        <Monitor v-else class="size-7" aria-hidden="true" />
        <p class="sandbox-desktop__overlay-text m-0 text-[length:var(--app-text-md)] leading-relaxed">{{ statusText }}</p>
        <Button v-if="actionLabel" size="sm"
                :variant="status === 'idle' || status === 'needs_provision' || status === 'paused' ? 'default' : 'outline'"
                @click.stop="start">
          {{ actionLabel }}
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { CircleAlert, Clock, Info, Loader2, Monitor } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { useSandboxDesktop } from '@/composables/useSandboxDesktop'

const props = defineProps<{
  sessionId: string
  agentId?: string
  agentSourceTenantId?: string | number | null
}>()

const { t } = useI18n()
const screenRef = ref<HTMLElement | null>(null)

const desktop = useSandboxDesktop(
  toRef(props, 'sessionId'),
  toRef(props, 'agentId'),
  toRef(props, 'agentSourceTenantId'),
)
const status = desktop.status

// Composable uses 'starting' on first paint (lookup in flight) and 'idle'
// for IDLE_DISCONNECTED. :key="sessionId" remounts this component, so the
// flag resets per session.
const hasConnected = ref(false)
watch(status, (next) => {
  if (next === 'connected') hasConnected.value = true
})

const statusText = computed(() => {
  switch (status.value) {
    case 'starting': return t('chat.sandbox.desktopStarting')
    case 'unsupported': return t('chat.sandbox.desktopUnsupported')
    case 'busy': return t('chat.sandbox.desktopBusy')
    case 'start_failed': return t('chat.sandbox.desktopStartFailed')
    case 'rebuilt': return t('chat.sandbox.desktopRebuilt')
    case 'needs_provision': return t('chat.sandbox.desktopNeedsProvision')
    case 'paused': return t('chat.sandbox.desktopPaused')
    case 'unauthorized': return t('chat.sandbox.authRevoked')
    case 'disconnected': return t('chat.sandbox.desktopDisconnected')
    case 'error': return t('chat.sandbox.desktopDisconnected')
    case 'idle':
      return hasConnected.value
        ? t('chat.sandbox.desktopIdleDisconnected')
        : t('chat.sandbox.desktopNotStarted')
    default: return t('chat.sandbox.desktopNotStarted')
  }
})

// unsupported 是配置问题，重试一万次也一样，所以不给按钮。
const actionLabel = computed(() => {
  switch (status.value) {
    case 'idle':
      return hasConnected.value
        ? t('chat.sandbox.desktopRetry')
        : t('chat.sandbox.desktopStart')
    case 'paused': return t('chat.sandbox.desktopStart')
    case 'needs_provision': return t('chat.sandbox.desktopCreateAndStart')
    case 'start_failed':
    case 'rebuilt':
    case 'busy':
    case 'disconnected':
    case 'error': return t('chat.sandbox.desktopRetry')
    default: return ''
  }
})

function start() {
  if (!screenRef.value) return
  desktop.connect(screenRef.value, { provision: true })
}

function connectLookup() {
  if (!screenRef.value) {
    void nextTick(() => {
      if (screenRef.value) desktop.connect(screenRef.value, { provision: false })
    })
    return
  }
  desktop.connect(screenRef.value, { provision: false })
}

onMounted(() => {
  connectLookup()
})

// 兜底的活动信号：只有后端 opcode 解析降级时才真正生效，composable 内部已按
// 30 秒 debounce。
function onUserActivity() {
  desktop.reportActivity()
}

onBeforeUnmount(() => desktop.dispose())

defineExpose({ start })
</script>
