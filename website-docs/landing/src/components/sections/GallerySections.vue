<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { buttonVariants } from '@/components/ui/button'
import Section from '@/components/site/Section.vue'
import { guide, pilotageSlides, workSlides } from '@/data/product'
import ProductGallery from './ProductGallery.vue'
</script>

<template>
  <Section id="work" eyebrow="02 · Au quotidien" title="Bases, agents et automatisations">
    <template #action>
      <a :class="buttonVariants({ variant: 'outline' })" :href="guide('01-getting-started/03-quickstart')">Prise en main <ArrowRight /></a>
    </template>
    <ProductGallery id="work-gallery" label="Au quotidien" :slides="workSlides" />
  </Section>
  <Section id="pilotage" eyebrow="03 · Pilotage" title="Garde-fous, évaluations et coûts" subtitle="Des contrôles sur chaque échange, des campagnes de test et le coût réel de chaque réponse." tinted>
    <ProductGallery id="pilotage-gallery" label="Pilotage" :slides="pilotageSlides" />
  </Section>
</template>
