<template>
  <Button
    type="button"
    variant="outline"
    size="sm"
    class="gs-ui h-auto min-h-8 max-w-full whitespace-normal"
    :class="`ext-cta--${variant}`"
    :title="hint"
    @click="emit('click')"
  >
    <span class="inline-flex size-4 shrink-0 items-center justify-center text-[var(--integration-accent,var(--primary))]" aria-hidden="true">
      <slot name="icon" />
    </span>
    <span class="leading-normal [overflow-wrap:anywhere]">{{ label }}</span>
    <span class="inline-flex size-4 shrink-0 items-center justify-center text-muted-foreground" aria-hidden="true">
      <AppIcon name="jump" />
    </span>
  </Button>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
withDefaults(
  defineProps<{
    label: string
    hint?: string
    variant?: 'chrome' | 'claw'
  }>(),
  { variant: 'chrome' },
)

const emit = defineEmits<{
  click: []
}>()
</script>
