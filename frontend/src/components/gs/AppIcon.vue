<script setup lang="ts">
/** Icône Lucide à partir d'un nom (ancien nom t-icon ou nom GsKnora). Voir lib/iconMap.ts. */
import { computed } from 'vue'
import { resolveIcon } from '@/lib/iconMap'

// Sans taille, l'icône suit la taille de police (1em), comme t-icon.
const props = withDefaults(defineProps<{ name?: string | null; size?: string | number }>(), { size: '1em' })
const icon = computed(() => resolveIcon(props.name))
</script>

<template>
  <component :is="icon" v-if="icon" :size="size" aria-hidden="true" class="shrink-0" />
</template>
