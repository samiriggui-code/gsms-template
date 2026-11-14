<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { buttonVariants } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import Section from '@/components/site/Section.vue'
import { company } from '@/data/company'

const e = company.engine
</script>

<template>
  <Section id="engine" :eyebrow="e.eyebrow" :title="e.title" :subtitle="e.subtitle">
    <template #action>
      <a :class="buttonVariants({ variant: 'outline' })" :href="e.productAnchor">{{ e.cta }} <ArrowRight /></a>
    </template>
    <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <li v-for="(f, i) in e.features" :key="f.title" data-reveal>
        <Card class="h-full gap-3 shadow-xs">
          <CardHeader>
            <span class="font-mono text-xs text-muted-foreground">0{{ i + 1 }}</span>
            <CardTitle class="text-base font-semibold">{{ f.title }}</CardTitle>
          </CardHeader>
          <CardContent><p class="text-[15px] leading-relaxed text-muted-foreground">{{ f.text }}</p></CardContent>
        </Card>
      </li>
    </ul>
  </Section>
</template>
