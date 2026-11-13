<template>
  <Badge :variant="tag.variant === 'light-outline' ? 'outline' : tagVariant(tag.theme)" class="status-tag"
    :class="{ 'status-tag--pending': tag.variant === 'light-outline' }">{{ label || stateLabel(code) }}</Badge>
</template>

<script setup lang="ts">
/**
 * Statut : libellé renvoyé par l'API (`label`) ou, à défaut, libellé du code (pageKit.etats.*). Vert pour un état
 * satisfaisant, rouge pour une alerte, gris sinon (contour gris pour un état intermédiaire).
 */
import { Badge } from '@/components/ui/badge'
import { tagVariant } from '@/lib/tagVariant'
import { computed } from 'vue'
import { stateLabel, stateTag } from './format'

const props = withDefaults(defineProps<{ code?: string | null; label?: string | null }>(), { code: null, label: null })
const tag = computed(() => stateTag(props.code))
</script>

<style scoped>
.status-tag { flex-shrink: 0; white-space: nowrap; }
/* État intermédiaire : contour gris foncé, lisible sans couleur. */
.status-tag--pending { border-color: var(--td-text-color-placeholder); }
</style>
