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
    <!-- Fond uni (crème du thème), sans halo ni grille : rendu sobre façon claude.ai. -->
    <Container class="grid items-center gap-12 pt-14 pb-16 sm:pt-20 lg:grid-cols-[1.15fr_0.85fr] lg:pb-24">
      <div class="gs-page-in">
        <Badge variant="outline" class="mb-6 gap-2 rounded-full bg-card px-3 py-1 text-xs font-normal text-muted-foreground">
          <span class="size-1.5 rounded-full bg-primary" />
          {{ company.brandName }} · {{ h.eyebrow }}
        </Badge>
        <h1 id="gis-hero-title" class="font-serif text-4xl leading-[1.1] font-normal tracking-tight text-balance sm:text-5xl lg:text-6xl">
          {{ titleBase }}
          <span class="text-primary">{{ h.titleHighlight }}</span>
        </h1>
        <p class="mt-6 max-w-xl text-lg leading-relaxed text-pretty text-muted-foreground">{{ h.subtitle }}</p>
        <div class="mt-8 flex flex-col gap-3 sm:flex-row">
          <a :class="buttonVariants({ size: 'lg' })" href="#booking">{{ h.primary }} <ArrowRight /></a>
          <a :class="buttonVariants({ size: 'lg', variant: 'outline' })" href="#poles">{{ h.secondary }}</a>
        </div>
        <dl class="mt-10 grid max-w-lg grid-cols-3 divide-x rounded-xl border bg-card shadow-xs">
          <div v-for="st in h.stats" :key="st.label" class="px-3 py-4 text-center">
            <dt class="font-serif text-2xl font-normal sm:text-3xl">{{ st.value }}</dt>
            <dd class="mt-1 text-xs text-muted-foreground sm:text-sm">{{ st.label }}</dd>
          </div>
        </dl>
      </div>
      <div class="gs-page-in relative mx-auto w-full max-w-md [animation-delay:80ms]" aria-hidden="true">
        <img src="/docs/_home/brand-gis/symbol-claude.svg" alt="" width="420" height="420" class="relative mx-auto h-auto w-1/2 sm:w-3/4 lg:w-full" />
      </div>
    </Container>
  </section>
</template>
