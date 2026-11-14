<template>
  <main class="gs-ui flex h-full min-w-0 flex-col overflow-auto bg-background px-4 pt-4 pb-6 md:px-8 md:pt-6 md:pb-8">
    <header class="mb-4" style="--wails-draggable: drag">
      <h2 class="text-2xl font-semibold text-foreground md:text-3xl">{{ t('pilotage.title') }}</h2>
      <p class="mt-1.5 max-w-3xl text-sm leading-relaxed text-muted-foreground">{{ t('pilotage.description') }}</p>
    </header>
    <!-- Barre commune des pages de ressources. Pas de bascule Liste / Grille : les onglets montrent des tableaux de bord.
         Recherche seulement sur la liste des jeux de test, la seule filtrable dans le navigateur
         (les avis sont paginés par le serveur, les coûts sont des graphiques). -->
    <GsResourceToolbar :tab="tab" :tabs="tabs" :tabs-label="t('pilotage.title')"
      :search="searchable ? search : undefined" :search-placeholder="t('pilotage.searchEvalSets')"
      @update:tab="onTab" @update:search="(value) => (search = value ?? '')" />
    <section class="w-full pt-4">
      <CostDashboardPanel v-if="tab === 'costs'" />
      <EvalSuitePanel v-if="tab === 'evaluations'" :query="search" @editing="(value) => (editingEvalSet = value)"
        @clear-query="search = ''" />
      <FeedbackReviewPanel v-if="tab === 'feedback'" />
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import GsResourceToolbar from '@/components/gs/GsResourceToolbar.vue'
import CostDashboardPanel from '@/components/pilotage/CostDashboardPanel.vue'
import EvalSuitePanel from '@/components/pilotage/EvalSuitePanel.vue'
import FeedbackReviewPanel from '@/components/pilotage/FeedbackReviewPanel.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// Workspace monitoring: what the agents answer, and what it costs.
const tabs = computed(() => [
  { value: 'costs', label: t('costDashboard.title') },
  { value: 'evaluations', label: t('evalSuiteSettings.title') },
  { value: 'feedback', label: t('answerFeedback.review.tab') },
])

const tab = computed(() => {
  const wanted = String(route.params.tab || '')
  return tabs.value.some((item) => item.value === wanted) ? wanted : tabs.value[0].value
})

const onTab = (value: string | undefined) => {
  if (!value || value === tab.value) return
  void router.replace({ name: 'pilotage', params: { tab: value } })
}

// Recherche dans les jeux de test ; masquée pendant l'édition d'un jeu.
const search = ref('')
const editingEvalSet = ref(false)
const searchable = computed(() => tab.value === 'evaluations' && !editingEvalSet.value)
watch(tab, () => {
  search.value = ''
  editingEvalSet.value = false
})
</script>
