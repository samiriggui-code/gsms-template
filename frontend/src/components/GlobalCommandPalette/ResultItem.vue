<template>
  <!-- Ligne de résultat : Item shadcn rendu en bouton. La navigation clavier reste celle de la palette
       (index sélectionné tenu par l'hôte), d'où un Item et non un CommandItem. -->
  <Item
    as="button"
    type="button"
    size="sm"
    :class="['cmdk-item', { 'cmdk-item--selected': selected }]"
    :data-cmdk-index="index"
    @click="$emit('primary')"
    @mousemove="onHover"
  >
    <div class="cmdk-item__icon">
      <slot name="icon">
        <ResourceIcon v-if="iconName === 'assistant'" type="assistant" :size="14" />
        <AppIcon v-else :name="iconName" :size="14" />
      </slot>
    </div>
    <div class="cmdk-item__body">
      <div class="cmdk-item__title">
        <slot name="title">
          <span>{{ title }}</span>
        </slot>
        <Badge v-if="badge" :variant="badgeVariantMap[badgeVariant || 'default']" class="cmdk-item__badge">
          {{ badge }}
        </Badge>
        <span v-if="score != null" class="cmdk-item__score">{{ (score * 100).toFixed(0) }}%</span>
      </div>
      <div v-if="$slots.subtitle || subtitle" class="cmdk-item__subtitle">
        <slot name="subtitle">
          <span>{{ subtitle }}</span>
        </slot>
      </div>
    </div>
    <div class="cmdk-item__actions">
      <slot name="actions" />
      <span v-if="shortcut" class="cmdk-item__shortcut">
        <Kbd>⌘</Kbd><Kbd>{{ shortcut }}</Kbd>
      </span>
    </div>
  </Item>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import { Badge } from '@/components/ui/badge'
import { Item } from '@/components/ui/item'
import { Kbd } from '@/components/ui/kbd'

/**
 * A single result row inside the command palette.
 * Host component owns selection state; this one just mirrors it via the
 * `selected` prop and emits hover/primary events.
 */
defineProps<{
  index: number
  selected?: boolean
  iconName?: string
  title?: string
  subtitle?: string
  badge?: string
  badgeVariant?: 'vector' | 'keyword' | 'default'
  score?: number
  /** Visible hint for the ⌘N shortcut that triggers this row (N: 1-9). */
  shortcut?: number | string
}>()

const badgeVariantMap = {
  vector: 'info',
  keyword: 'warning',
  default: 'secondary',
} as const

const emit = defineEmits<{
  (e: 'primary'): void
  (e: 'hover', index: number): void
}>()

const onHover = (e: MouseEvent) => {
  const idx = Number((e.currentTarget as HTMLElement).dataset.cmdkIndex)
  if (!Number.isNaN(idx)) emit('hover', idx)
}
</script>

<style lang="less" scoped>
// Ajustements de l'Item shadcn : alignement en haut, sans retour à la ligne, texte à gauche.
.cmdk-item {
  align-items: flex-start;
  flex-wrap: nowrap;
  gap: 10px;
  width: 100%;
  padding: 8px 12px;
  cursor: pointer;
  text-align: left;
  font: inherit;
  color: var(--foreground);
}

.cmdk-item--selected {
  background: var(--accent);
}

.cmdk-item__icon {
  flex-shrink: 0;
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--muted-foreground);
  margin-top: 2px;
}

.cmdk-item__body {
  flex: 1;
  min-width: 0;
}

.cmdk-item__title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--app-text-md);
  font-weight: 500;
  line-height: 20px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.cmdk-item__badge {
  padding: 0 6px;
}

.cmdk-item__score {
  margin-left: auto;
  font-size: var(--app-text-xs);
  color: var(--muted-foreground);
  flex-shrink: 0;
}

.cmdk-item__subtitle {
  margin-top: 2px;
  font-size: var(--app-text-sm);
  line-height: 18px;
  color: var(--muted-foreground);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
  word-break: break-word;
}

.cmdk-item__actions {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 4px;
}

.cmdk-item__shortcut {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  opacity: 0.55;
  transition: opacity 0.1s;
}

.cmdk-item--selected .cmdk-item__shortcut {
  opacity: 1;
}

:deep(.search-highlight) {
  background: rgba(255, 213, 0, 0.35);
  color: inherit;
  padding: 0 1px;
  border-radius: 2px;
}
</style>
