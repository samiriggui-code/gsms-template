<script setup lang="ts">
import { ArrowRight, ExternalLink } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { buttonVariants } from '@/components/ui/button'
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import Section from '@/components/site/Section.vue'
import { APP_URL } from '@/data/company'
import { guide } from '@/data/product'
</script>

<template>
  <Section id="get-started" eyebrow="Commencer" title="Choisissez votre mode d’utilisation.">
    <div class="grid gap-4 md:grid-cols-3">
      <Card data-reveal class="border-primary/40 shadow-xs ring-1 ring-primary/15">
        <CardHeader><Badge class="rounded-full">En ligne</Badge><CardTitle class="mt-2 font-serif text-xl font-normal">Espace pro GsKnora</CardTitle></CardHeader>
        <CardContent class="flex-1"><p class="text-[15px] leading-relaxed text-muted-foreground">Connectez-vous à votre espace hébergé par Global-IT-SS et interrogez vos bases dès aujourd’hui.</p></CardContent>
        <CardFooter><a :class="buttonVariants({ class: 'w-full' })" :href="APP_URL" target="_blank" rel="noreferrer">Ouvrir l’espace pro <ExternalLink /></a></CardFooter>
      </Card>
      <Card data-reveal class="shadow-xs">
        <CardHeader><Badge variant="secondary" class="rounded-full">Accompagnement</Badge><CardTitle class="mt-2 font-serif text-xl font-normal">Un projet avec nous</CardTitle></CardHeader>
        <CardContent class="flex-1"><p class="text-[15px] leading-relaxed text-muted-foreground">Nous préparons vos bases, vos agents et vos garde-fous avec vous, puis formons l’équipe.</p></CardContent>
        <CardFooter><a :class="buttonVariants({ variant: 'outline', class: 'w-full' })" href="#booking">Prendre rendez-vous <ArrowRight /></a></CardFooter>
      </Card>
      <Card data-reveal class="shadow-xs">
        <CardHeader><Badge variant="secondary" class="rounded-full">Auto-hébergement</Badge><CardTitle class="mt-2 font-serif text-xl font-normal">Sur votre infrastructure</CardTitle></CardHeader>
        <CardContent class="flex-1"><p class="text-[15px] leading-relaxed text-muted-foreground">Docker, avec vos modèles, votre stockage et votre réseau.</p></CardContent>
        <CardFooter><a :class="buttonVariants({ variant: 'outline', class: 'w-full' })" :href="guide('01-getting-started/02-installation')">Guide d’installation <ArrowRight /></a></CardFooter>
      </Card>
    </div>
  </Section>
</template>
