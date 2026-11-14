<script setup lang="ts">
import { ExternalLink } from '@lucide/vue'
import Container from './Container.vue'
import { APP_URL, company } from '@/data/company'
import { docs, guide } from '@/data/product'

const f = company.footer
const year = new Date().getFullYear()
</script>

<template>
  <footer class="border-t">
    <Container class="flex flex-col gap-6 py-10 md:flex-row md:items-center md:justify-between">
      <div class="flex flex-col gap-3">
        <a href="/" aria-label="Accueil Global-IT-SS" class="flex w-fit items-center gap-3">
          <img src="/docs/_home/brand-gis/symbol-claude.svg" alt="" width="40" height="40" loading="lazy" class="size-10" />
          <span class="wk-brand-lockup">
            <span class="wk-brand-name">{{ company.brandName }}</span>
            <span class="wk-brand-tagline">{{ company.brandTagline }}</span>
          </span>
        </a>
        <p class="text-sm text-muted-foreground">
          {{ f.tagline }}
          <a class="font-medium text-foreground hover:text-primary" href="#product">{{ f.engineCredit }}</a>
          ·
          <a class="inline-flex items-center gap-1 font-medium text-foreground hover:text-primary" :href="APP_URL" target="_blank" rel="noreferrer">{{ f.proSpace }} <ExternalLink class="size-3.5" /></a>
        </p>
      </div>
      <nav aria-label="Navigation pied de page" class="flex flex-wrap gap-x-6 gap-y-2 text-sm text-muted-foreground">
        <a class="hover:text-foreground" :href="docs">Documentation</a>
        <a class="hover:text-foreground" href="#booking">Rendez-vous</a>
        <a class="hover:text-foreground" :href="guide('01-getting-started/07-licences-credits')">Licences et crédits</a>
      </nav>
    </Container>
    <Container class="border-t py-5 text-xs text-muted-foreground">© {{ year }} Global-IT-SS · Moteur IA GsKnora</Container>
  </footer>
</template>
