<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { buttonVariants } from '@/components/ui/button'
import Container from '@/components/site/Container.vue'
import { company } from '@/data/company'

const h = company.hero
const titleBase = h.title.replace(h.titleHighlight, '').trim()
</script>

<template>
  <section id="top" aria-labelledby="gis-hero-title" class="relative overflow-hidden">
    <!-- Halo de marque et grille discrète derrière le titre -->
    <div aria-hidden="true" class="pointer-events-none absolute inset-0 -z-10">
      <div class="absolute -top-40 left-1/2 h-[520px] w-[900px] -translate-x-1/2 rounded-full bg-primary/15 blur-3xl dark:bg-primary/20" />
      <div class="absolute top-40 -right-40 size-[360px] rounded-full bg-brand-cyan/15 blur-3xl" />
      <div class="absolute inset-0 bg-[linear-gradient(to_right,var(--wk-rule-soft)_1px,transparent_1px),linear-gradient(to_bottom,var(--wk-rule-soft)_1px,transparent_1px)] mask-[radial-gradient(ellipse_at_top,black_30%,transparent_75%)] bg-size-[48px_48px]" />
    </div>
    <Container class="grid items-center gap-12 pt-14 pb-16 sm:pt-20 lg:grid-cols-[1.15fr_0.85fr] lg:pb-24">
      <div>
        <Badge variant="outline" class="mb-6 gap-2 rounded-full bg-background/70 px-3 py-1 text-xs backdrop-blur">
          <span class="size-1.5 rounded-full bg-primary" />
          {{ company.brandName }} · {{ h.eyebrow }}
        </Badge>
        <h1 id="gis-hero-title" class="text-4xl leading-[1.08] font-bold text-balance sm:text-5xl lg:text-6xl">
          {{ titleBase }}
          <span class="bg-linear-to-r from-primary via-brand-cyan to-primary bg-clip-text text-transparent">{{ h.titleHighlight }}</span>
        </h1>
        <p class="mt-6 max-w-xl text-lg leading-relaxed text-pretty text-muted-foreground">{{ h.subtitle }}</p>
        <div class="mt-8 flex flex-col gap-3 sm:flex-row">
          <a :class="buttonVariants({ size: 'lg' })" href="#booking">{{ h.primary }} <ArrowRight /></a>
          <a :class="buttonVariants({ size: 'lg', variant: 'outline' })" href="#poles">{{ h.secondary }}</a>
        </div>
        <dl class="mt-10 grid max-w-lg grid-cols-3 divide-x rounded-xl border bg-card/70 backdrop-blur">
          <div v-for="st in h.stats" :key="st.label" class="px-3 py-4 text-center">
            <dt class="font-display text-2xl font-bold sm:text-3xl">{{ st.value }}</dt>
            <dd class="mt-1 text-xs text-muted-foreground sm:text-sm">{{ st.label }}</dd>
          </div>
        </dl>
      </div>
      <div class="relative mx-auto w-full max-w-md" aria-hidden="true">
        <div class="absolute inset-6 rounded-full bg-linear-to-br from-primary/30 to-brand-cyan/30 blur-3xl" />
        <img src="/docs/_home/brand-gis/symbol.png" alt="" width="420" height="420" class="relative mx-auto h-auto w-1/2 drop-shadow-2xl sm:w-3/4 lg:w-full" />
      </div>
    </Container>
  </section>
</template>
