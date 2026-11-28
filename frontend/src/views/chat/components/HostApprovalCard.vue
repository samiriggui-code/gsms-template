<template>
  <div class="host-approval gs-ui" :class="{ 'is-resolved': resolved }">
    <div class="host-approval__header">
      <AppIcon class="host-approval__icon" :name="headerIcon" />
      <span class="host-approval__title">{{ $t(titleKey) }}</span>
      <span v-if="!resolved && secondsLeft >= 0" class="host-approval__timer" :class="timerClass">
        {{ formatCountdown(secondsLeft) }}
      </span>
      <span v-else-if="resolved" class="host-approval__status">{{ statusLine }}</span>
    </div>

    <div class="host-approval__body">
      <template v-if="host.command">
        <div class="host-approval__label">{{ $t('agentStream.hostApproval.command') }}</div>
        <pre class="host-approval__code">{{ host.command }}</pre>
      </template>

      <template v-if="host.skill_name">
        <div class="host-approval__label">{{ $t('agentStream.hostApproval.skillName') }}</div>
        <pre class="host-approval__code">{{ host.skill_name }}</pre>
      </template>

      <template v-if="envLines.length">
        <div class="host-approval__label">{{ $t('agentStream.hostApproval.env') }}</div>
        <pre class="host-approval__code">{{ envLines.join('\n') }}</pre>
      </template>

      <template v-if="host.stdin">
        <div class="host-approval__label">{{ $t('agentStream.hostApproval.stdin') }}</div>
        <pre class="host-approval__code is-muted">{{ host.stdin }}</pre>
      </template>

      <template v-for="script in host.scripts || []" :key="script.path">
        <div class="host-approval__label">{{ $t('agentStream.hostApproval.script') }}{{ $t('common.colonSeparator') }}{{ script.path }}</div>
        <pre class="host-approval__code is-muted">{{ script.content }}</pre>
      </template>

      <template v-if="host.reason === 'file_write'">
        <div class="host-approval__label">{{ $t('agentStream.hostApproval.grantPath') }}</div>
        <pre class="host-approval__code">{{ host.file_path }}</pre>
        <div class="host-approval__meta">
          {{ $t('agentStream.hostApproval.writeMode') }}{{ $t('common.colonSeparator') }}{{ writeModeLabel }} ·
          {{ $t('agentStream.hostApproval.writeBytes', { bytes: host.write_bytes || 0 }) }} ·
          {{ $t('agentStream.hostApproval.fileOnly') }}
        </div>
        <template v-if="host.write_preview">
          <Button variant="ghost" size="sm"
            class="h-auto self-start gap-1 p-0 font-normal text-muted-foreground hover:bg-transparent dark:hover:bg-transparent"
            :aria-expanded="previewExpanded" @click="previewExpanded = !previewExpanded">
            <AppIcon :name="previewExpanded ? 'chevron-down' : 'chevron-right'" />
            {{ $t('agentStream.hostApproval.preview') }}
          </Button>
          <pre v-if="previewExpanded" class="host-approval__code is-muted">{{ host.write_preview }}</pre>
          <div v-if="previewExpanded && previewTruncated" class="host-approval__meta">
            {{ $t('agentStream.hostApproval.previewTruncated') }}
          </div>
        </template>
      </template>

      <template v-if="host.grant_path && host.reason !== 'file_write'">
        <div class="host-approval__label">{{ $t('agentStream.hostApproval.grantPath') }}</div>
        <pre class="host-approval__code">{{ host.grant_path }}</pre>
        <ToggleGroup type="single" variant="outline" size="sm" :model-value="access" v-if="!resolved && canNarrowAccess(host)" @update:model-value="(v) => { if (v) { access = v as typeof access; } }">
          <ToggleGroupItem value="write" class="px-3">{{ $t('agentStream.hostApproval.accessWrite') }}</ToggleGroupItem>
          <ToggleGroupItem value="read" class="px-3">{{ $t('agentStream.hostApproval.accessRead') }}</ToggleGroupItem>
        </ToggleGroup>
      </template>

      <div v-if="showsRerunNotice(host, resolved)" class="host-approval__notice">
        <AppIcon name="info-circle" />
        <span>{{ $t('agentStream.hostApproval.firstAttemptRan') }}</span>
      </div>

      <template v-if="!resolved && sessionRules.length">
        <div class="host-approval__label">{{ $t('agentStream.hostApproval.sessionRules') }}</div>
        <pre class="host-approval__code is-muted">{{ sessionRules.join('\n') }}</pre>
      </template>

      <template v-if="host.denial_snippet">
        <Button variant="ghost" size="sm"
          class="h-auto self-start gap-1 p-0 font-normal text-muted-foreground hover:bg-transparent dark:hover:bg-transparent"
          :aria-expanded="snippetExpanded" @click="snippetExpanded = !snippetExpanded">
          <AppIcon :name="snippetExpanded ? 'chevron-down' : 'chevron-right'" />
          {{ $t('agentStream.hostApproval.snippet') }}
        </Button>
        <pre v-if="snippetExpanded" class="host-approval__code is-muted">{{ host.denial_snippet }}</pre>
      </template>
    </div>

    <div v-if="!resolved" class="host-approval__actions">
      <Button variant="outline" size="sm" :disabled="submitting" @click="submit('reject', 'once')">
        {{ $t('agentStream.hostApproval.reject') }}
      </Button>
      <Button v-if="host.allow_session" variant="outline" size="sm" class="border-primary text-primary hover:text-primary"
        :disabled="submitting" @click="submit('approve', 'session')">
        {{ $t('agentStream.hostApproval.approveSession') }}
      </Button>
      <Button size="sm" :disabled="submitting"
        @click="submit('approve', 'once')">
        <Spinner v-if="submitting" />
        {{ $t('agentStream.hostApproval.approveOnce') }}
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import AppIcon from '@/components/gs/AppIcon.vue'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { toast } from 'vue-sonner'
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { resolveToolApproval } from '@/api/mcp-service'
import {
  buildHostResolveBody,
  canNarrowAccess,
  clearComposerApproval,
  hostApprovalTitleKey,
  hostEnvLines,
  sessionRuleLabels,
  showsRerunNotice,
  type HostApprovalAccess,
  type HostApprovalPayload,
  type HostApprovalScope,
} from './hostApproval'

const props = defineProps<{
  pendingId: string
  host: HostApprovalPayload
  timeoutSeconds?: number
  requestedAt?: number
  resolved?: boolean
  approved?: boolean
  resolveReason?: string
  resolveScope?: string
}>()

const { t } = useI18n()
const submitting = ref(false)
const snippetExpanded = ref(false)
const previewExpanded = ref(false)
const PREVIEW_LIMIT = 64 * 1024
const access = ref<HostApprovalAccess>(props.host.grant_access === 'read' ? 'read' : 'write')
const now = ref(Date.now())
let timer: ReturnType<typeof setInterval> | null = null

const titleKey = computed(() => hostApprovalTitleKey(props.host.reason))
const sessionRules = computed(() => sessionRuleLabels(props.host))
const envLines = computed(() => hostEnvLines(props.host))
const previewTruncated = computed(() => (props.host.write_preview?.length || 0) >= PREVIEW_LIMIT)
const writeModeLabel = computed(() => {
  switch (props.host.write_mode) {
    case 'append':
      return t('agentStream.hostApproval.writeModeAppend')
    case 'edit':
      return t('agentStream.hostApproval.writeModeEdit')
    default:
      return t('agentStream.hostApproval.writeModeOverwrite')
  }
})

const secondsLeft = computed(() => {
  if (props.resolved) return -1
  const deadline = (props.requestedAt || 0) * 1000 + (props.timeoutSeconds || 600) * 1000
  return Math.max(0, Math.floor((deadline - now.value) / 1000))
})

const timerClass = computed(() => {
  if (secondsLeft.value <= 30) return 'timer-critical'
  if (secondsLeft.value <= 120) return 'timer-warning'
  return ''
})

const headerIcon = computed(() => {
  if (!props.resolved) return 'secured'
  return props.approved ? 'check-circle' : 'close-circle'
})

const statusLine = computed(() => {
  if (!props.approved) return t('agentStream.hostApproval.rejectedTag')
  return props.resolveScope === 'session'
    ? t('agentStream.hostApproval.approvedSession')
    : t('agentStream.hostApproval.approvedOnce')
})

function formatCountdown(s: number): string {
  if (s < 60) return t('agentStream.toolApproval.countdownShort', { seconds: s })
  return `${Math.floor(s / 60)}:${(s % 60).toString().padStart(2, '0')}`
}

onMounted(() => {
  timer = setInterval(() => {
    now.value = Date.now()
  }, 1000)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})

const submit = async (decision: 'approve' | 'reject', scope: HostApprovalScope) => {
  if (props.resolved || submitting.value) return
  submitting.value = true
  try {
    await resolveToolApproval(
      props.pendingId,
      buildHostResolveBody(decision, {
        scope,
        access: access.value,
        proposedAccess: props.host.grant_access,
        allowSession: props.host.allow_session,
        reason: decision === 'reject' ? t('agentStream.hostApproval.userRejected') : undefined,
      }),
    )
    // The resolved SSE event may be held back like the prompt was.
    clearComposerApproval(props.pendingId)
    toast.success(t('agentStream.hostApproval.submitted'))
  } catch (e: any) {
    const msg = e?.response?.data?.error?.message || e?.message || t('agentStream.hostApproval.submitFailed')
    toast.error(msg)
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped lang="less">
.host-approval {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px 16px;
  border: 1px solid var(--td-component-border);
  border-radius: var(--app-radius-xl);
  background: var(--td-bg-color-container);
  box-shadow: 0 6px 24px rgba(0, 0, 0, 0.08);

  &.is-resolved {
    box-shadow: none;
    opacity: 0.85;
  }
}

.host-approval__header {
  display: flex;
  align-items: center;
  gap: 8px;
}

.host-approval__icon {
  font-size: var(--app-text-2xl);
  color: var(--td-brand-color);
}

.host-approval__title {
  flex: 1;
  min-width: 0;
  font-size: var(--app-text-base);
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.host-approval__timer,
.host-approval__status {
  flex-shrink: 0;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
  font-variant-numeric: tabular-nums;

  &.timer-warning {
    color: var(--td-warning-color);
  }

  &.timer-critical {
    color: var(--td-error-color);
  }
}

.host-approval__body {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.host-approval__label {
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);
}

.host-approval__code {
  margin: 0;
  padding: 8px 10px;
  max-height: 160px;
  overflow: auto;
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-secondarycontainer);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: var(--app-text-sm);
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
  color: var(--td-text-color-primary);

  &.is-muted {
    color: var(--td-text-color-secondary);
  }
}

.host-approval__meta {
  font-size: var(--app-text-sm);
  color: var(--td-text-color-secondary);

  code {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    word-break: break-all;
  }
}

.host-approval__notice {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 8px 10px;
  border-radius: var(--app-radius-md);
  background: var(--td-warning-color-1);
  color: var(--td-warning-color-8);
  font-size: var(--app-text-sm);
  line-height: 1.5;
}

.host-approval__actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding-top: 4px;
}
</style>
