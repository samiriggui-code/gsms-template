<script setup lang="ts">
import { onMounted } from 'vue'
import { mountSiteChat } from '../../shared/site-chat'
import SiteFooter from '@/components/site/SiteFooter.vue'
import SiteHeader from '@/components/site/SiteHeader.vue'
import BenefitsSection from '@/components/sections/BenefitsSection.vue'
import CapabilitiesSection from '@/components/sections/CapabilitiesSection.vue'
import EcosystemSection from '@/components/sections/EcosystemSection.vue'
import EnterpriseSection from '@/components/sections/EnterpriseSection.vue'
import GallerySections from '@/components/sections/GallerySections.vue'
import GetStartedSection from '@/components/sections/GetStartedSection.vue'
import ProductSection from '@/components/sections/ProductSection.vue'
import { APP_URL } from '@/data/site'

// Bulle de discussion, si un canal est attribué à la landing dans Paramètres > Intégration web.
onMounted(() => { void mountSiteChat('homepage', APP_URL) })
</script>

<template>
  <div class="flex min-h-full flex-col bg-background text-foreground">
    <a class="fixed top-[-100px] left-4 z-50 rounded-md bg-foreground px-4 py-2 text-background focus:top-3" href="#main">Aller au contenu</a>
    <SiteHeader />
    <main id="main" class="flex-1">
      <!-- Landing produit GsKnora. Les sections vitrine Global-IT-SS (CompanyHero, PolesSection, EngineIntro,
           TrustSection, BookingSection, ContactSection, data/company.ts) restent dans le dossier pour le futur
           dépôt Global-IT-SS ; elles ne sont plus affichées ici. -->
      <ProductSection />
      <BenefitsSection />
      <CapabilitiesSection />
      <GallerySections />
      <EcosystemSection />
      <EnterpriseSection />
      <GetStartedSection />
    </main>
    <SiteFooter />
  </div>
</template>
