<template>
  <div
    class="chat-memory-step gs-ui"
    :class="variant === 'root'
      ? 'memory-root'
      : ['tree-child', 'memory-step', { 'tree-child-last': isLast }]"
  >
    <div
      class="memory-header"
      role="button"
      tabindex="0"
      :aria-expanded="expanded"
      @click="emit('toggle')"
      @keydown.enter.prevent="emit('toggle')"
      @keydown.space.prevent="emit('toggle')"
    >
      <ChatTimelineIcon v-if="variant !== 'root'" class="memory-icon" name="bookmark" />
      <span class="memory-name">{{ t('chat.memoryUsedCount', { count: memories.length }) }}</span>
      <ChatTimelineIcon width="14" height="14" class="memory-chevron" :name="expanded ? 'chevron-down' : 'chevron-right'" />
    </div>

    <div v-if="expanded" class="memory-detail-content">
      <div v-for="memory in memories" :key="memory.id" class="memory-row group/memory">
        <span class="memory-kind">{{ memoryKindLabel(memory.kind) }}</span>
        <span class="memory-text">{{ memory.content }}</span>
        <Button
          variant="ghost"
          size="icon-xs"
          class="ml-auto shrink-0 text-muted-foreground opacity-0 transition-opacity hover:bg-transparent hover:text-destructive focus-visible:text-destructive focus-visible:opacity-100 group-hover/memory:opacity-100 disabled:opacity-50 dark:hover:bg-transparent"
          :disabled="forgettingId === memory.id"
          :title="t('chat.memoryForget')"
          :aria-label="t('chat.memoryForget')"
          @click.stop="emit('forget', memory)"
        >
          <AppIcon name="delete" />
        </Button>
      </div>
      <p class="memory-hint">{{ t('chat.memoryHint') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import ChatTimelineIcon from '@/components/ChatTimelineIcon.vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { useI18n } from 'vue-i18n'

type Memory = { id: string; kind: string; content: string }

withDefaults(
  defineProps<{
    memories: Memory[]
    expanded?: boolean
    // A step sits inside an existing timeline; a root leads a turn that has no
    // timeline of its own, so it lines up with the collapsed headers next to it
    // instead of pretending to be a branch of something.
    variant?: 'step' | 'root'
    isLast?: boolean
    forgettingId?: string
  }>(),
  { variant: 'step' },
)

const emit = defineEmits<{
  (event: 'toggle'): void
  (event: 'forget', memory: Memory): void
}>()

const { t } = useI18n()

const MEMORY_KINDS = ['profile', 'preference', 'fact', 'task', 'interest'] as const

const memoryKindLabel = (kind: string) => {
  if ((MEMORY_KINDS as readonly string[]).includes(kind)) {
    return t(`memorySettings.kinds.${kind}`)
  }
  return t('memorySettings.kinds.fact')
}
</script>

<style scoped lang="less">
// Layout for the step variant comes from the host timeline's .tree-child rules,
// which reach this component through its root element. Everything inside it has
// to be styled here.
.memory-header {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 24px;
  cursor: pointer;
  user-select: none;

  &:focus-visible {
    outline: none;

    .memory-name, .memory-icon {
      color: var(--td-text-color-primary);
    }
  }
}

.memory-icon {
  position: absolute;
  left: -42px;
  top: 3px;
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  color: var(--agent-step-icon-color, var(--td-text-color-secondary));
}

.memory-name {
  font-size: var(--agent-step-text-size, 14px);
  line-height: 1.55;
  font-weight: 400;
  color: var(--agent-step-color, var(--td-text-color-secondary));
  word-break: break-word;
}

.memory-chevron {
  flex-shrink: 0;
  font-size: var(--app-text-md);
  color: var(--agent-step-icon-color, var(--td-text-color-secondary));
}

.memory-root {
  margin: 0;

  .memory-header {
    gap: 6px;
    min-height: 22px;
    line-height: 22px;

    &:hover .memory-name {
      color: var(--td-text-color-primary);
    }
  }

  .memory-chevron {
    font-size: var(--app-text-base);
    color: currentColor;
  }
}

.memory-detail-content {
  width: 100%;
  margin-top: 4px;
  font-size: var(--agent-step-summary-size, 13px);
  line-height: 1.55;
  color: var(--agent-step-color, var(--td-text-color-secondary));
}

.memory-row {
  display: flex;
  width: 100%;
  align-items: baseline;
  gap: 8px;
  padding: 2px 0;
}

// A plain label would run straight into the sentence ("个人信息在做医疗影像
// …"), so the kind reads as a tag rather than as the first words of the memory.
.memory-kind {
  flex-shrink: 0;
  padding: 0 6px;
  border-radius: 3px;
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-placeholder);
  font-size: var(--app-text-sm);
  line-height: 18px;
}

.memory-text {
  flex: 1 1 auto;
  min-width: 0;
  word-break: break-word;
}

.memory-hint {
  margin: 6px 0 0;
  color: var(--td-text-color-placeholder);
}
</style>
