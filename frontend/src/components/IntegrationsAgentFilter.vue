<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
    <Button type="button" variant="ghost" size="xs" class="gs-ui max-w-[220px] gap-1 px-1.5 text-muted-foreground"
      :class="{ 'bg-primary/10 text-primary hover:bg-primary/10 hover:text-primary': modelValue }"
      :aria-label="ariaLabel">
      <AppIcon name="filter" :size="14" class="shrink-0" />
      <span v-if="selectedAgentName" class="min-w-0 flex-1 truncate text-xs font-medium">{{ selectedAgentName }}</span>
      <AppIcon name="chevron-down" :size="12" class="shrink-0 opacity-70" />
    </Button>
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
import { Button } from '@/components/ui/button'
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
