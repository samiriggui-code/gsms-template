<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import Section from '@/components/site/Section.vue'
import { iconFor } from '@/components/site/icons'
import { modes } from '@/data/product'

const linkClass = 'inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline underline-offset-4'
</script>

<template>
  <Section id="capabilities" eyebrow="01 · La connaissance au travail" title="Question-réponse, agents et pilotage"
    subtitle="Le RAG pour interroger vos sources, les agents pour les tâches en plusieurs étapes, le pilotage pour garder la main sur la qualité et les coûts." tinted>
    <div class="grid gap-4 lg:grid-cols-3">
      <Card v-for="mode in modes" :key="mode.label" data-reveal class="h-full shadow-xs">
        <CardHeader class="flex flex-row items-center justify-between">
          <span class="flex size-9 items-center justify-center rounded-lg bg-muted text-foreground"><component :is="iconFor(mode.icon)" class="size-5" /></span>
          <span class="font-mono text-xs tracking-wider text-muted-foreground">{{ mode.number }} / {{ mode.label.toUpperCase() }}</span>
        </CardHeader>
        <CardContent class="flex flex-1 flex-col gap-3">
          <CardTitle class="font-serif text-xl font-normal">{{ mode.title }}</CardTitle>
          <CardDescription class="text-[15px] leading-relaxed">{{ mode.description }}</CardDescription>
          <ul class="mt-auto flex flex-wrap gap-2 pt-3"><li v-for="tag in mode.tags" :key="tag"><Badge variant="secondary">{{ tag }}</Badge></li></ul>
        </CardContent>
        <CardFooter class="flex-wrap gap-x-5 gap-y-2 border-t pt-5">
          <a :class="linkClass" :href="mode.link">Découvrir {{ mode.label }} <ArrowRight class="size-4" /></a>
          <a v-for="item in mode.related" :key="item.href" :class="linkClass" :href="item.href">{{ item.label }} <ArrowRight class="size-4" /></a>
        </CardFooter>
      </Card>
    </div>
  </Section>
</template>
