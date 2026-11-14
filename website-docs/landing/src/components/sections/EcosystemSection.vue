<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import IntegrationMark from '@/components/site/IntegrationMark.vue'
import Section from '@/components/site/Section.vue'
import { clients, dataSources, modelProviders } from '@/data/brands'
import { guide } from '@/data/product'

const linkClass = 'inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline underline-offset-4'
const chip = 'gap-1.5 px-2.5 py-1 text-sm font-normal [&>img]:size-4 [&>svg]:size-4'
</script>

<template>
  <Section id="ecosystem" eyebrow="04 · Intégrations" title="Sources de données et intégrations"
    subtitle="Synchronisez Confluence, GitLab, Notion et d’autres sources, puis interrogez via le site, la messagerie, le serveur MCP ou l’API.">
    <div class="grid items-stretch gap-4 lg:grid-cols-[1fr_auto_1fr]">
      <Card data-reveal class="shadow-xs">
        <CardHeader><CardTitle class="text-base font-semibold">Importer et synchroniser</CardTitle><CardDescription class="text-[15px]">Fichiers, pages web ou connecteurs externes, avec mises à jour incrémentales.</CardDescription></CardHeader>
        <CardContent><ul class="flex flex-wrap gap-2"><li v-for="item in dataSources" :key="item.name"><Badge variant="outline" :class="chip"><IntegrationMark :item="item" /></Badge></li></ul></CardContent>
        <CardFooter class="mt-auto"><a :class="linkClass" :href="guide('03-features/10-datasource')">Connecteurs de données <ArrowRight class="size-4" /></a></CardFooter>
      </Card>
      <div data-reveal class="flex flex-col items-center justify-center gap-3 rounded-xl border bg-muted/50 px-8 py-8 text-center lg:w-64">
        <img src="/docs/_home/brand-gis/symbol-claude.svg" alt="" width="72" height="72" loading="lazy" class="size-14" />
        <p class="font-serif text-lg">Moteur GsKnora</p>
        <p class="text-xs leading-relaxed text-muted-foreground">Comprendre · Rechercher · Raisonner · Agir</p>
      </div>
      <Card data-reveal class="shadow-xs">
        <CardHeader><CardTitle class="text-base font-semibold">Dans vos outils habituels</CardTitle><CardDescription class="text-[15px]">Bulle de discussion sur votre site, messageries, clients MCP et API.</CardDescription></CardHeader>
        <CardContent class="flex flex-col gap-4">
          <ul class="flex flex-wrap gap-2"><li v-for="item in clients" :key="item.name"><Badge variant="outline" :class="chip"><IntegrationMark :item="item" /></Badge></li></ul>
          <div class="rounded-lg bg-muted p-4">
            <p class="text-sm font-semibold">Partager les connaissances via le serveur MCP</p>
            <p class="mt-1 text-sm text-muted-foreground">Connectez Claude, Cursor et autres outils IA à la base de l’équipe pour interroger et citer vos sources.</p>
            <a :class="[linkClass, 'mt-2']" :href="guide('03-features/08-mcp')">Configurer le serveur MCP <ArrowRight class="size-4" /></a>
          </div>
        </CardContent>
        <CardFooter class="mt-auto"><a :class="linkClass" :href="guide('03-features/13-embed-channel')">Bulle sur votre site <ArrowRight class="size-4" /></a></CardFooter>
      </Card>
    </div>
    <div data-reveal class="mt-6 flex flex-col gap-4 rounded-xl border bg-muted/50 p-5 lg:flex-row lg:items-center">
      <p class="shrink-0 text-sm font-medium">Modèles à votre choix, via OpenRouter ou en local <a :class="[linkClass, 'ml-2']" :href="guide('03-features/06-models')">Voir la liste <ArrowRight class="size-4" /></a></p>
      <ul class="flex flex-wrap gap-2 lg:ml-auto"><li v-for="item in modelProviders" :key="item.name"><Badge variant="outline" :class="[chip, 'bg-background']"><IntegrationMark :item="item" /></Badge></li></ul>
    </div>
  </Section>
</template>
