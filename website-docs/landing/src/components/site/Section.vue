<script setup lang="ts">
import { cn } from '@/lib/utils'
import Container from './Container.vue'

defineProps<{ id: string; eyebrow?: string; title: string; subtitle?: string; tinted?: boolean }>()
</script>

<template>
  <!-- Section de la landing : fond alterné, repère discret, titre serif, sous-titre, action à droite.
       data-reveal : apparition en fondu au défilement (style.css). -->
  <section :id="id" :aria-labelledby="`${id}-title`" :class="cn('py-16 sm:py-24', tinted && 'border-y border-border/60 bg-muted/50')">
    <Container>
      <div data-reveal class="mb-10 flex flex-col gap-4 sm:mb-14 md:flex-row md:items-end md:justify-between md:gap-10">
        <div class="max-w-2xl">
          <p v-if="eyebrow" class="mb-3 text-sm font-medium text-primary">{{ eyebrow }}</p>
          <h2 :id="`${id}-title`" class="font-serif text-3xl font-normal tracking-tight text-balance sm:text-4xl">
            <slot name="title">{{ title }}</slot>
          </h2>
          <p v-if="subtitle" class="mt-4 text-base leading-relaxed text-pretty text-muted-foreground sm:text-lg">{{ subtitle }}</p>
        </div>
        <div v-if="$slots.action" class="shrink-0"><slot name="action" /></div>
      </div>
      <slot />
    </Container>
  </section>
</template>
