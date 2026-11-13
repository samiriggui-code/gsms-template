<script setup lang="ts">
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import Container from './Container.vue'

defineProps<{ id: string; eyebrow?: string; title: string; subtitle?: string; tinted?: boolean }>()
</script>

<template>
  <!-- Section de la landing : fond alterné, badge, titre, sous-titre, action à droite. -->
  <section :id="id" :aria-labelledby="`${id}-title`" :class="cn('py-16 sm:py-24', tinted && 'border-y bg-muted/60')">
    <Container>
      <div class="mb-10 flex flex-col gap-4 sm:mb-14 md:flex-row md:items-end md:justify-between md:gap-10">
        <div class="max-w-2xl">
          <Badge v-if="eyebrow" variant="info" class="mb-4 rounded-full px-3 py-1 tracking-wide uppercase">{{ eyebrow }}</Badge>
          <h2 :id="`${id}-title`" class="text-3xl font-bold text-balance sm:text-4xl">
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
