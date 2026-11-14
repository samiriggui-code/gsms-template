<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import Section from '@/components/site/Section.vue'
import { iconFor } from '@/components/site/icons'
import { guide } from '@/data/product'

const items = [
  { icon: 'server', title: 'Déploiement et stockage', text: 'Sur notre serveur en France ou sur votre infrastructure avec Docker. Modèles et stockage interchangeables, inférence locale possible.', link: guide('01-getting-started/02-installation'), cta: 'Guide d’installation' },
  { icon: 'shield', title: 'Utilisateurs et ressources', text: 'Comptes, administrateurs, rôles par espace, partage, clés API et permissions d’exécution des agents.', link: guide('03-features/20-platform-admin'), cta: 'Gestion des utilisateurs' },
  { icon: 'trace', title: 'Audit et supervision', text: 'Journal des garde-fous, journaux d’espace, file de tâches et tableau de bord des coûts.', link: guide('03-features/16-observability'), cta: 'Observabilité' },
]
</script>

<template>
  <Section id="enterprise" eyebrow="05 · Pour votre équipe" title="Déploiement privé, droits adaptés à l’équipe." subtitle="Espaces de travail, membres et permissions, journaux d’activité et suivi des tâches." tinted>
    <div class="grid gap-4 md:grid-cols-3">
      <Card v-for="item in items" :key="item.title" data-reveal class="shadow-xs">
        <CardHeader><span class="flex size-9 items-center justify-center rounded-lg bg-muted text-foreground"><component :is="iconFor(item.icon)" class="size-5" /></span></CardHeader>
        <CardContent class="flex flex-1 flex-col gap-2"><CardTitle class="text-base font-semibold">{{ item.title }}</CardTitle><CardDescription class="text-[15px] leading-relaxed">{{ item.text }}</CardDescription></CardContent>
        <CardFooter><a class="inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline underline-offset-4" :href="item.link">{{ item.cta }} <ArrowRight class="size-4" /></a></CardFooter>
      </Card>
    </div>
  </Section>
</template>
