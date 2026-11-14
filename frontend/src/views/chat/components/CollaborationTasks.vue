<template>
  <Button variant="ghost"
    class="child-task-row h-auto min-h-6 w-full justify-start gap-3 rounded-sm p-0 text-left font-normal hover:bg-transparent disabled:opacity-100 dark:hover:bg-transparent"
    :class="{ 'is-running': task.status === 'running' }" :disabled="!task.sessionId || disabled" @click="$emit('open', task)">
    <ChatTimelineIcon class="child-task-icon" name="agent" :active="task.status === 'running' && !motionPaused" />
    <span class="child-task-name" :class="{ 'is-running': task.status === 'running' }">{{ task.displayName || t('agentStream.collaboration.unnamed') }}</span>
    <span class="child-task-activity" :class="task.status">{{ activity }}</span>
    <ChatTimelineIcon class="child-task-chevron" name="chevron-right" width="14" height="14" />
  </Button>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ChatTimelineIcon from '@/components/ChatTimelineIcon.vue'
import { Button } from '@/components/ui/button'
import type { CollaborationTaskView } from '@/utils/collaborationDisplay'
const props = defineProps<{ task: CollaborationTaskView; disabled?: boolean; motionPaused?: boolean; toolLabel: (name: string) => string }>()
defineEmits<{ open: [task: CollaborationTaskView] }>()
const { t } = useI18n()
const activity = computed(() => {
  if (props.task.status === 'running' && props.task.progress?.tool_name) {
    const phase = props.task.progress.phase
    const key = ['tool_running', 'tool_succeeded', 'tool_failed'].includes(phase || '') ? phase : 'tool_running'
    return `${t(`agentStream.collaboration.phase.${key}`)} · ${props.toolLabel(props.task.progress.tool_name)}`
  }
  return t(`agentStream.collaboration.status.${props.task.status}`)
})
</script>
<style scoped lang="less">
// Racine : Button shadcn (ghost) ; ne restent ici que la couleur d'étape et les effets sur les enfants.
.child-task-row {
  position: relative;
  isolation: isolate;
  color: var(--agent-step-color, var(--muted-foreground));
  &:hover:not(:disabled) {
    .child-task-name, .child-task-icon { color: var(--foreground); }
    .child-task-chevron { opacity: 1; transform: translateX(1px); }
  }
}
.child-task-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  color: inherit;
}
.child-task-row.is-running {
  &::before {
    content: '';
    position: absolute;
    inset: -2px -6px;
    z-index: -1;
    border-radius: var(--app-radius-sm, 6px);
    pointer-events: none;
    background: linear-gradient(100deg,
      transparent 30%,
      color-mix(in srgb, var(--td-text-color-primary) 5%, transparent) 50%,
      transparent 70%) 0 0 / 250% 100%;
    animation: child-task-sweep 2.8s ease-in-out infinite;
  }
}
.child-task-name {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--agent-step-text-size, 14px);
  line-height: 1.55;
  transition: color var(--app-motion-fast);
}
.child-task-name.is-running {
  background: linear-gradient(90deg,
    var(--agent-step-color, var(--td-text-color-secondary)) 30%,
    var(--td-text-color-primary) 50%,
    var(--agent-step-color, var(--td-text-color-secondary)) 70%) 0 0 / 300% 100%;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  animation: child-task-shimmer 2.4s linear infinite;
}
.child-task-activity {
  flex-shrink: 0;
  max-width: 50%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--td-text-color-placeholder);
  font-size: var(--agent-step-summary-size, 13px);
  line-height: 1.55;
}
.child-task-activity.waiting, .child-task-activity.needs_attention { color: var(--td-warning-color); }
.child-task-activity.failed { color: var(--td-error-color); }
.child-task-chevron {
  flex-shrink: 0;
  width: 14px;
  height: 14px;
  margin-left: -6px;
  color: var(--td-text-color-placeholder);
  opacity: 0;
  transition: opacity var(--app-motion-fast), transform var(--app-motion-fast);
}
.child-task-row:disabled .child-task-chevron { display: none; }
@keyframes child-task-shimmer {
  from { background-position: 100% 0; }
  to { background-position: 0 0; }
}
@keyframes child-task-sweep {
  from { background-position: 100% 0; }
  to { background-position: -50% 0; }
}
@media (prefers-reduced-motion: reduce) {
  .child-task-name.is-running { animation: none; color: var(--agent-step-color, var(--td-text-color-secondary)); background: none; }
  .child-task-row.is-running::before { display: none; }
  .child-task-chevron { transition: none; }
}
</style>
