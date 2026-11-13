<template>
  <main class="pilotage-page">
    <header class="pilotage-page__header" style="--wails-draggable: drag">
      <h2>{{ t('pilotage.title') }}</h2>
      <p class="pilotage-page__subtitle">{{ t('pilotage.description') }}</p>
      <t-tabs :value="tab" class="pilotage-page__tabs" @change="onTab">
        <t-tab-panel v-for="item in tabs" :key="item.key" :value="item.key" :label="item.label" />
      </t-tabs>
    </header>
    <section class="pilotage-page__main">
      <CostDashboardPanel v-if="tab === 'costs'" />
      <EvalSuitePanel v-if="tab === 'evaluations'" />
      <FeedbackReviewPanel v-if="tab === 'feedback'" />
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import CostDashboardPanel from '@/components/pilotage/CostDashboardPanel.vue'
import EvalSuitePanel from '@/components/pilotage/EvalSuitePanel.vue'
import FeedbackReviewPanel from '@/components/pilotage/FeedbackReviewPanel.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// Workspace monitoring: what the agents answer, and what it costs.
const tabs = computed(() => [
  { key: 'costs', label: t('costDashboard.title') },
  { key: 'evaluations', label: t('evalSuiteSettings.title') },
  { key: 'feedback', label: t('answerFeedback.review.tab') },
])

const tab = computed(() => {
  const wanted = String(route.params.tab || '')
  return tabs.value.some((item) => item.key === wanted) ? wanted : tabs.value[0].key
})

const onTab = (value: string | number) => {
  void router.replace({ name: 'pilotage', params: { tab: String(value) } })
}
</script>

<style lang="less" scoped>
.pilotage-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
  overflow: auto;
  padding: 24px 32px 32px;
  background: var(--td-bg-color-container);
}

.pilotage-page__header h2 {
  margin: 0;
  font-size: var(--app-text-3xl);
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.pilotage-page__subtitle {
  margin: 6px 0 0;
  font-size: var(--app-text-md);
  color: var(--td-text-color-secondary);
}

.pilotage-page__tabs {
  margin-top: 12px;
}

.pilotage-page__main {
  max-width: 1200px;
  padding-top: 16px;
}

// 390 px : marges réduites, comme les autres pages du back-office.
@media (max-width: 720px) {
  .pilotage-page {
    padding: 16px 16px 24px;
  }

  .pilotage-page__header h2 {
    font-size: var(--app-text-2xl);
  }
}
</style>
