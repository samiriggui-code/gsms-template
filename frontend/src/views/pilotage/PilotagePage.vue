<template>
  <main class="gs-ui flex h-full min-w-0 flex-col overflow-auto bg-background px-4 pt-4 pb-6 md:px-8 md:pt-6 md:pb-8">
    <header style="--wails-draggable: drag">
      <h2 class="text-2xl font-semibold text-foreground md:text-3xl">{{ t('pilotage.title') }}</h2>
      <p class="mt-1.5 max-w-3xl text-sm leading-relaxed text-muted-foreground">{{ t('pilotage.description') }}</p>
      <Tabs :model-value="tab" class="mt-4" @update:model-value="onTab">
        <TabsList class="h-auto w-full flex-wrap justify-start sm:w-auto">
          <TabsTrigger v-for="item in tabs" :key="item.key" :value="item.key" class="flex-none">
            <component :is="item.icon" class="size-4" />
            {{ item.label }}
          </TabsTrigger>
        </TabsList>
      </Tabs>
    </header>
    <section class="w-full max-w-[1200px] pt-4">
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
import { ChartColumnIcon, ClipboardCheckIcon, ThumbsUpIcon } from '@lucide/vue'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import CostDashboardPanel from '@/components/pilotage/CostDashboardPanel.vue'
import EvalSuitePanel from '@/components/pilotage/EvalSuitePanel.vue'
import FeedbackReviewPanel from '@/components/pilotage/FeedbackReviewPanel.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// Workspace monitoring: what the agents answer, and what it costs.
const tabs = computed(() => [
  { key: 'costs', label: t('costDashboard.title'), icon: ChartColumnIcon },
  { key: 'evaluations', label: t('evalSuiteSettings.title'), icon: ClipboardCheckIcon },
  { key: 'feedback', label: t('answerFeedback.review.tab'), icon: ThumbsUpIcon },
])

const tab = computed(() => {
  const wanted = String(route.params.tab || '')
  return tabs.value.some((item) => item.key === wanted) ? wanted : tabs.value[0].key
})

const onTab = (value: string | number) => {
  void router.replace({ name: 'pilotage', params: { tab: String(value) } })
}
</script>
