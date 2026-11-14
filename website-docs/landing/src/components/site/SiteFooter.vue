<script setup lang="ts">
import { ExternalLink } from '@lucide/vue'
import { siteBrand } from '../../../../shared/header'
import BrandMark from './BrandMark.vue'
import Container from './Container.vue'
import { APP_URL } from '@/data/site'
import { docs, guide } from '@/data/product'
const year = new Date().getFullYear()
</script>

<template>
  <footer class="border-t">
    <Container class="flex flex-col gap-6 py-10 md:flex-row md:items-center md:justify-between">
      <div class="flex flex-col gap-3">
        <a href="/" aria-label="Accueil GsKnora" class="flex w-fit items-center gap-3">
          <BrandMark />
          <span class="wk-brand-lockup">
            <span class="wk-brand-name">{{ siteBrand.name }}</span>
            <span class="wk-brand-tagline">{{ siteBrand.tagline }}</span>
          </span>
        </a>
        <p class="text-sm text-muted-foreground">
          L’IA qui connaît vos documents et agit pour vous.
          <a class="inline-flex items-center gap-1 font-medium text-foreground hover:text-primary" :href="APP_URL" target="_blank" rel="noreferrer">Se connecter <ExternalLink class="size-3.5" /></a>
        </p>
      </div>
      <nav aria-label="Navigation pied de page" class="flex flex-wrap gap-x-6 gap-y-2 text-sm text-muted-foreground">
        <a class="hover:text-foreground" :href="docs">Documentation</a>
        <a class="hover:text-foreground" :href="guide('01-getting-started/03-quickstart')">Démarrage rapide</a>
        <a class="hover:text-foreground" :href="guide('01-getting-started/07-licences-credits')">Licences et crédits</a>
      </nav>
    </Container>
    <Container class="border-t py-5 text-xs text-muted-foreground">© {{ year }} GsKnora</Container>
  </footer>
</template>
