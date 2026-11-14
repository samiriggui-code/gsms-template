<template>
  <Empty class="pk-empty flex-none" :class="compact ? 'p-5' : 'px-4 pt-10 pb-12'" role="status">
    <EmptyHeader>
      <PkIllustration :n="illustrationN" :height="compact ? 96 : 140" />
      <EmptyTitle>{{ title }}</EmptyTitle>
      <EmptyDescription v-if="description">{{ description }}</EmptyDescription>
    </EmptyHeader>
    <EmptyContent v-if="$slots.default" class="flex-row flex-wrap justify-center"><slot /></EmptyContent>
  </Empty>
</template>

<script setup lang="ts">
/** État vide illustré des listes (loupe, 33.svg), sur le composant Empty de shadcn-vue. */
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import PkIllustration from './PkIllustration.vue'

withDefaults(defineProps<{ title: string; description?: string; illustrationN?: number; compact?: boolean }>(),
  { description: '', illustrationN: 33, compact: false })
</script>
