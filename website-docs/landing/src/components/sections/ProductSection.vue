<script setup lang="ts">
import { ArrowRight, Cpu, ExternalLink, ServerCog, ShieldCheck } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { buttonVariants } from '@/components/ui/button'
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
    <div aria-hidden="true" class="pointer-events-none absolute inset-x-0 top-0 -z-10 h-[480px] bg-gradient-to-b from-primary/8 to-transparent" />
    <Container>
      <div class="mx-auto max-w-3xl text-center">
        <Badge variant="info" class="mb-5 rounded-full px-3 py-1 tracking-wide uppercase">Moteur IA · GsKnora</Badge>
        <h2 id="hero-title" class="text-4xl leading-tight font-bold text-balance sm:text-5xl">
          Trouvez la bonne réponse, <span class="text-primary">et mettez la connaissance en action.</span>
        </h2>
        <p class="mt-5 text-lg leading-relaxed text-pretty text-muted-foreground">Le moteur de connaissances de Global-IT-SS. Centralisez les documents de l’équipe pour le question-réponse, les agents et les tâches planifiées.</p>
        <div class="mt-8 flex flex-col justify-center gap-3 sm:flex-row">
          <a :class="buttonVariants({ size: 'lg' })" href="#get-started">Commencer <ArrowRight /></a>
          <a :class="buttonVariants({ size: 'lg', variant: 'outline' })" :href="APP_URL" target="_blank" rel="noreferrer"><ExternalLink /> Espace pro</a>
        </div>
      </div>
      <figure class="relative mx-auto mt-12 max-w-6xl sm:mt-16">
        <div aria-hidden="true" class="absolute -inset-4 -z-10 rounded-3xl bg-gradient-to-tr from-primary/20 via-brand-cyan/10 to-transparent blur-2xl" />
        <div class="overflow-hidden rounded-xl border bg-card shadow-2xl ring-1 ring-foreground/5">
          <div class="flex items-center gap-1.5 border-b bg-muted/60 px-4 py-2.5" aria-hidden="true">
            <span class="size-2.5 rounded-full bg-foreground/15" /><span class="size-2.5 rounded-full bg-foreground/15" /><span class="size-2.5 rounded-full bg-foreground/15" />
            <span class="ml-3 truncate rounded-md bg-background px-3 py-0.5 font-mono text-xs text-muted-foreground">app.global-it-ss.com</span>
          </div>
          <img src="/docs/_home/product/gs-knowledge-bases.png" alt="GsKnora : bases de connaissances de l’espace de travail, menu Agents, Automatisations et Pilotage" width="1920" height="1013" class="h-auto w-full" />
        </div>
      </figure>
      <ul class="mx-auto mt-10 flex max-w-4xl flex-col items-center justify-center gap-4 text-sm text-muted-foreground sm:flex-row sm:gap-10">
        <li v-for="item in trustBar" :key="item.label" class="flex items-center gap-2"><component :is="item.icon" class="size-4 text-primary" />{{ item.label }}</li>
      </ul>
    </Container>
  </section>
</template>
