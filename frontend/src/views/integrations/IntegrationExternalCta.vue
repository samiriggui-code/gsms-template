<template>
  <button
    type="button"
    class="ext-cta gs-ui"
    :class="`ext-cta--${variant}`"
    :title="hint"
    @click="emit('click')"
  >
    <span class="ext-cta__badge" aria-hidden="true">
      <slot name="icon" />
    </span>
    <span class="ext-cta__label">{{ label }}</span>
    <span class="ext-cta__arrow-wrap" aria-hidden="true">
      <AppIcon name="jump" class="ext-cta__arrow" />
    </span>
  </button>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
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
