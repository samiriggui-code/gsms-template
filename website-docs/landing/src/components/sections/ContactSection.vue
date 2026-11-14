<script setup lang="ts">
import { Clock, Mail, MapPin, Phone } from '@lucide/vue'
import Section from '@/components/site/Section.vue'
import { company } from '@/data/company'

const c = company.contact
const rows = [
  { icon: Mail, label: c.email, value: c.emailValue, href: `mailto:${c.emailValue}` },
  ...(c.phoneValue ? [{ icon: Phone, label: c.phone, value: c.phoneValue, href: `tel:${c.phoneValue.replace(/\s/g, '')}` }] : []),
  { icon: Clock, label: c.hours, value: c.hoursValue, href: undefined as string | undefined },
  { icon: MapPin, label: c.zone, value: c.zoneValue, href: undefined as string | undefined },
]
</script>

<template>
  <Section id="contact" :eyebrow="c.eyebrow" :title="c.title" tinted>
    <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <li v-for="row in rows" :key="row.label" data-reveal class="flex items-start gap-4 rounded-xl border bg-card p-5 shadow-xs">
        <span class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-foreground"><component :is="row.icon" class="size-5" /></span>
        <div class="min-w-0">
          <p class="text-sm text-muted-foreground">{{ row.label }}</p>
          <a v-if="row.href" class="mt-1 block font-medium break-words hover:text-primary" :href="row.href">{{ row.value }}</a>
          <p v-else class="mt-1 font-medium">{{ row.value }}</p>
        </div>
      </li>
    </ul>
  </Section>
</template>
