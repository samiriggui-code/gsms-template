<script setup lang="ts">
import { CircleCheck } from '@lucide/vue'
import Section from '@/components/site/Section.vue'
import { company } from '@/data/company'

const t = company.trust
</script>

<template>
  <Section id="trust" :eyebrow="t.eyebrow" :title="t.title" :subtitle="t.subtitle" tinted>
    <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <li v-for="v in t.values" :key="v.title" data-reveal class="flex gap-3 rounded-xl border bg-card p-5 shadow-xs">
        <CircleCheck class="mt-0.5 size-5 shrink-0 text-primary" />
        <div>
          <h3 class="font-semibold">{{ v.title }}</h3>
          <p class="mt-2 text-[15px] leading-relaxed text-muted-foreground">{{ v.text }}</p>
        </div>
      </li>
    </ul>
  </Section>
</template>
