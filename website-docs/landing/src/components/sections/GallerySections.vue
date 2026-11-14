<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { buttonVariants } from '@/components/ui/button'
import Section from '@/components/site/Section.vue'
import { experienceSlides, guide, pilotageSlides, workSlides } from '@/data/product'
import ProductGallery from './ProductGallery.vue'
</script>

<template>
  <Section id="work" eyebrow="02 · Au quotidien" title="Bases, agents et automatisations">
    <template #action>
      <a :class="buttonVariants({ variant: 'outline' })" :href="guide('01-getting-started/03-quickstart')">Prise en main <ArrowRight /></a>
    </template>
    <ProductGallery id="work-gallery" label="Au quotidien" :slides="workSlides" />
  </Section>
  <Section id="experience" eyebrow="03 · Expérience" title="Conversation, voix et thèmes" subtitle="Une interface sobre et rapide, sur ordinateur comme sur iPhone, qui prend les couleurs de votre entreprise." tinted>
    <ProductGallery id="experience-gallery" label="Expérience" :slides="experienceSlides" />
  </Section>
  <Section id="pilotage" eyebrow="04 · Pilotage" title="Garde-fous, évaluations et coûts" subtitle="Des contrôles sur chaque échange, des campagnes de test et le coût réel de chaque réponse.">
    <ProductGallery id="pilotage-gallery" label="Pilotage" :slides="pilotageSlides" />
  </Section>
</template>
