<template>
  <div class="cmdk-group" v-if="$slots.default">
    <div class="cmdk-group__header">
      <span class="cmdk-group__label">{{ label }}</span>
      <span v-if="count != null" class="cmdk-group__count">({{ count }})</span>
      <span v-if="action" class="cmdk-group__spacer" />
      <Button type="button"
        v-if="action"
        variant="ghost"
        size="xs"
        class="cmdk-group__action"
        @click="$emit('action')"
      >
        {{ action }}
      </Button>
    </div>
    <div class="cmdk-group__body">
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'

defineProps<{
  label: string
  count?: number
  action?: string
}>()

defineEmits<{
  (e: 'action'): void
}>()
</script>

<style lang="less" scoped>
.cmdk-group {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 4px 0;

  & + & {
    border-top: 1px solid var(--td-component-stroke);
    margin-top: 4px;
    padding-top: 8px;
  }
}

.cmdk-group__header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px 2px;
  font-size: var(--app-text-xs);
  font-weight: 500;
  letter-spacing: 0.3px;
  color: var(--td-text-color-placeholder);
  text-transform: uppercase;
}

.cmdk-group__count {
  color: var(--td-text-color-disabled);
  font-weight: 400;
}

.cmdk-group__spacer {
  flex: 1;
}

// Bouton d'action (Button ghost xs) : pas de capitales héritées de l'en-tête, couleur de marque.
.cmdk-group__action {
  text-transform: none;
  letter-spacing: normal;
  font-weight: 400;
  color: var(--primary);

  &:hover {
    color: var(--primary);
    background: color-mix(in srgb, var(--primary) 8%, transparent);
  }
}

.cmdk-group__body {
  display: flex;
  flex-direction: column;
}
</style>
