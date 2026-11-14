<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import Section from '@/components/site/Section.vue'
import { poleIcons } from '@/components/site/icons'
import { company, POLES } from '@/data/company'

const p = company.poles
</script>

<template>
  <Section id="poles" :eyebrow="p.eyebrow" :title="p.title" :subtitle="p.subtitle" tinted>
    <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <li v-for="(pole, i) in POLES" :key="pole.slug" data-reveal>
        <a href="#booking" class="group block h-full">
          <Card class="h-full gap-4 shadow-xs transition-colors duration-150 group-hover:bg-accent/50 group-focus-visible:ring-3 group-focus-visible:ring-ring/50">
            <CardHeader class="flex flex-row items-center justify-between">
              <span class="flex size-9 items-center justify-center rounded-lg bg-muted text-foreground">
                <component :is="poleIcons[pole.slug]" class="size-5" />
              </span>
              <span class="font-mono text-xs text-muted-foreground">{{ String(i + 1).padStart(2, '0') }}</span>
            </CardHeader>
            <CardContent class="flex flex-1 flex-col gap-2">
              <CardTitle class="text-base font-semibold">{{ pole.name }}</CardTitle>
              <CardDescription class="text-[15px] leading-relaxed">{{ pole.description }}</CardDescription>
              <span class="mt-auto inline-flex items-center gap-1.5 pt-3 text-sm font-medium text-primary">
                {{ p.cta }} <ArrowRight class="size-4 transition-transform duration-150 group-hover:translate-x-0.5" />
              </span>
            </CardContent>
          </Card>
        </a>
      </li>
    </ul>
  </Section>
</template>
