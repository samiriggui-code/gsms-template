<template>
  <Button variant="ghost"
    class="shrink-0 gap-1 rounded-sm font-normal text-muted-foreground [--wails-draggable:no-drag] hover:text-primary active:text-primary"
    :class="[iconOnly ? 'size-7 p-0' : 'h-[26px] px-1.5 text-[13px] has-[>svg]:px-1.5', { 'bg-accent text-primary': active }]"
    :disabled="disabled" :aria-label="label" :title="iconOnly ? label : undefined" data-assistant-ignore>
    <ResourceIcon type="assistant" :size="iconSize ?? (iconOnly ? 16 : 14)" />
    <span v-if="!iconOnly" class="assistant-button__label">{{ label }}</span>
  </Button>
</template>

<script setup lang="ts">
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import { Button } from '@/components/ui/button'

defineProps<{
  label: string
  iconOnly?: boolean
  iconSize?: number
  active?: boolean
  disabled?: boolean
}>()
</script>
