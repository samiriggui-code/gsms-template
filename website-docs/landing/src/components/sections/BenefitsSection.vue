<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import Section from '@/components/site/Section.vue'
import { iconFor } from '@/components/site/icons'
import { benefits } from '@/data/product'
</script>

<template>
  <!-- GsKnora : ce que l'application apporte à une entreprise (bénéfices métier, fonctions réelles). -->
  <Section id="benefits" eyebrow="Pourquoi GsKnora" title="Mettre l’IA au service de votre métier, en gardant la maîtrise."
    subtitle="GsKnora connaît vos documents, cite ses sources et agit pour vous. Vous gardez la main sur les coûts, la qualité et vos données.">
    <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <li v-for="item in benefits" :key="item.title" data-reveal>
        <Card class="h-full gap-3 shadow-xs">
          <CardHeader class="flex flex-row items-center gap-3">
            <span class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-foreground"><component :is="iconFor(item.icon)" class="size-5" /></span>
            <CardTitle class="text-base font-semibold">{{ item.title }}</CardTitle>
          </CardHeader>
          <CardContent class="flex flex-1 flex-col gap-3">
            <CardDescription class="text-[15px] leading-relaxed">{{ item.text }}</CardDescription>
            <a v-if="item.link" class="mt-auto inline-flex items-center gap-1.5 text-sm font-medium text-primary underline-offset-4 hover:underline" :href="item.link">{{ item.cta }} <ArrowRight class="size-4" /></a>
          </CardContent>
        </Card>
      </li>
    </ul>
  </Section>
</template>
