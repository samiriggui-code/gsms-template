<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'

const props = defineProps<{ class?: HTMLAttributes['class'] }>()
</script>

<template>
  <!-- Fenêtre façon panneau d'artefact de claude.ai : carte arrondie, en-tête fin (icône, titre, actions),
       ombre douce. Apparaît en fondu au défilement (data-reveal, style.css). -->
  <figure data-reveal :class="cn('overflow-hidden rounded-2xl border bg-card text-card-foreground shadow-sm', props.class)">
    <div class="flex h-11 items-center justify-between gap-3 border-b px-4 text-sm">
      <span class="flex min-w-0 items-center gap-2 font-medium"><slot name="title" /></span>
      <span class="flex shrink-0 items-center gap-1 text-muted-foreground"><slot name="actions" /></span>
    </div>
    <slot />
  </figure>
</template>
