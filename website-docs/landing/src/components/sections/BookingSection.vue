<script setup lang="ts">
import { Card, CardContent } from '@/components/ui/card'
import Section from '@/components/site/Section.vue'
import { company } from '@/data/company'
import BookingForm from './BookingForm.vue'

const b = company.booking
</script>

<template>
  <Section id="booking" :eyebrow="b.eyebrow" :title="b.title" :subtitle="b.subtitle">
    <div class="grid gap-6 lg:grid-cols-[1.4fr_1fr]">
      <Card data-reveal class="shadow-xs"><CardContent><BookingForm /></CardContent></Card>
      <aside data-reveal class="rounded-xl border bg-muted/50 p-6">
        <h3 class="font-serif text-xl font-normal">{{ b.side.title }}</h3>
        <ol class="mt-5 space-y-5">
          <li v-for="(step, i) in b.side.steps" :key="step" class="flex gap-3">
            <span class="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary text-xs font-semibold text-primary-foreground">{{ i + 1 }}</span>
            <p class="pt-0.5 text-[15px] leading-relaxed text-muted-foreground">{{ step }}</p>
          </li>
        </ol>
      </aside>
    </div>
  </Section>
</template>
