<script setup lang="ts">
import { AppWindow as AppWindowIcon, ArrowRight, Cpu, ExternalLink, ServerCog, ShieldCheck } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { buttonVariants } from '@/components/ui/button'
import AppWindow from '@/components/site/AppWindow.vue'
import Container from '@/components/site/Container.vue'
import { APP_URL } from '@/data/company'

const trustBar = [
  { icon: ServerCog, label: 'Hébergé en France ou chez vous' },
  { icon: ShieldCheck, label: 'Vos données restent sous votre contrôle' },
  { icon: Cpu, label: 'Modèles au choix' },
]
</script>

<template>
  <!-- GsKnora : présentation produit -->
  <section id="product" aria-labelledby="hero-title" class="relative overflow-hidden border-t py-16 sm:py-24">
    <Container>
      <div data-reveal class="mx-auto max-w-3xl text-center">
        <Badge variant="outline" class="mb-5 rounded-full bg-card px-3 py-1 text-xs font-normal text-muted-foreground">Moteur IA · GsKnora</Badge>
        <h2 id="hero-title" class="font-serif text-4xl leading-tight font-normal tracking-tight text-balance sm:text-5xl">
          Trouvez la bonne réponse, <span class="text-primary">et mettez la connaissance en action.</span>
        </h2>
        <p class="mt-5 text-lg leading-relaxed text-pretty text-muted-foreground">La dernière-née des applications Global-IT-SS, pour les entreprises et pour toute personne qui veut faire entrer l’IA dans son métier. Centralisez les documents de l’équipe, posez vos questions à l’écrit ou à la voix, confiez des tâches à des agents et gardez la main sur la qualité et les coûts.</p>
        <div class="mt-8 flex flex-col justify-center gap-3 sm:flex-row">
          <a :class="buttonVariants({ size: 'lg' })" href="#get-started">Commencer <ArrowRight /></a>
          <a :class="buttonVariants({ size: 'lg', variant: 'outline' })" :href="APP_URL" target="_blank" rel="noreferrer"><ExternalLink /> Espace pro</a>
        </div>
      </div>
      <AppWindow class="mx-auto mt-12 max-w-6xl sm:mt-16">
        <template #title><AppWindowIcon class="size-4 text-muted-foreground" /><span class="truncate">Bases de connaissances</span></template>
        <template #actions><span class="truncate font-mono text-xs max-sm:hidden">app.global-it-ss.com</span></template>
        <img src="/docs/_home/product/gs-knowledge-bases.png" alt="GsKnora : bases de connaissances de l’espace de travail, menu Agents, Automatisations et Pilotage" width="2880" height="1800" class="h-auto w-full" />
      </AppWindow>
      <ul class="mx-auto mt-10 flex max-w-4xl flex-col items-center justify-center gap-4 text-sm text-muted-foreground sm:flex-row sm:gap-10">
        <li v-for="item in trustBar" :key="item.label" class="flex items-center gap-2"><component :is="item.icon" class="size-4 text-muted-foreground" />{{ item.label }}</li>
      </ul>
    </Container>
  </section>
</template>
