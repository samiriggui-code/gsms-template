<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
    <button type="button" class="integrations-agent-filter gs-ui" :class="{ 'integrations-agent-filter--active': modelValue }"
      :aria-label="ariaLabel">
      <AppIcon name="filter" :size="14" class="integrations-agent-filter__icon" />
      <span v-if="selectedAgentName" class="integrations-agent-filter__name">{{ selectedAgentName }}</span>
      <AppIcon name="chevron-down" :size="12" class="integrations-agent-filter__chevron" />
    </button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="start" class="gs-ui max-h-[280px] max-w-[240px] overflow-y-auto">
      <DropdownMenuItem v-for="opt in options" :key="opt.value || '__all'"
        :class="{ 'text-primary': opt.value === modelValue }" @select="onSelect({ value: opt.value })">
        <span class="truncate">{{ opt.content }}</span>
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>

<script setup lang="ts">
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CustomAgent } from '@/api/agent'

const props = defineProps<{
  modelValue: string
  agents: CustomAgent[]
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useI18n()

const selectedAgentName = computed(() => {
  if (!props.modelValue) return ''
  return props.agents.find((item) => item.id === props.modelValue)?.name || ''
})

const ariaLabel = computed(() =>
  selectedAgentName.value
    ? t('integrations.filterByAgentWithName', { name: selectedAgentName.value })
    : t('integrations.filterByAgent'),
)

const options = computed(() => [
  { content: t('integrations.filterAllAgents'), value: '' },
  ...props.agents.map((agent) => ({
    content: agent.name,
    value: agent.id,
    active: agent.id === props.modelValue,
  })),
])

function onSelect(data: { value?: string }) {
  emit('update:modelValue', data?.value || '')
}
</script>

<style scoped lang="less">
.integrations-agent-filter {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: 220px;
  padding: 2px 6px 2px 4px;
  border: none;
  border-radius: var(--app-radius-sm);
  background: transparent;
  color: var(--td-text-color-placeholder);
  cursor: pointer;
  transition: background var(--app-motion-base) ease, color var(--app-motion-base) ease;

  &:hover {
    background: var(--td-bg-color-container-hover);
    color: var(--td-text-color-secondary);
  }

  &--active {
    color: var(--td-brand-color);
    background: var(--td-bg-color-secondarycontainer);

    &:hover {
      color: var(--td-brand-color);
      background: var(--td-bg-color-secondarycontainer);
    }
  }

  &__icon {
    flex-shrink: 0;
  }

  &__name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--app-text-sm);
    font-weight: 500;
    color: inherit;
  }

  &__chevron {
    flex-shrink: 0;
    opacity: 0.7;
  }
}
</style>
