<template>
  <div class="eia-productions">
    <p class="eia-review" role="note">
      <t-icon name="error-circle" size="16px" aria-hidden="true" />
      <span>{{ t('espaceIa.productions.reviewBanner') }}</span>
    </p>
    <p v-if="readiness.sandbox === false" class="eia-nosandbox" role="note">
      <t-icon name="info-circle" size="16px" aria-hidden="true" />
      <span>{{ t('espaceIa.productions.noSandbox') }}</span>
      <t-button v-if="isAdmin" class="eia-nosandbox__action" theme="primary" variant="text" size="small"
        @click="uiStore.openSettings('sandbox')">
        {{ t('espaceIa.setupLinks.sandbox') }}
      </t-button>
    </p>
    <EspaceIaGuide :title="t('espaceIa.productions.examplesTitle')"
      :intro="t('espaceIa.productions.examplesIntro')" icon="lightbulb" storage-key="productions">
      <ul class="eia-examples">
        <li v-for="example in PRODUCTION_EXAMPLES" :key="example.id" class="eia-example">
          <span class="eia-example__badge" aria-hidden="true"><t-icon :name="example.icon" size="16px" /></span>
          <div class="eia-example__text">
            <h4 class="eia-example__title">{{ t(`espaceIa.productions.examples.${example.id}.title`) }}</h4>
            <p class="eia-example__desc">{{ t(`espaceIa.productions.examples.${example.id}.desc`) }}</p>
            <t-button class="eia-example__copy" theme="primary" variant="text" size="small" @click="copy(example)">
              <template #icon><t-icon name="copy" size="14px" /></template>
              {{ t('espaceIa.productions.copy') }}
            </t-button>
          </div>
        </li>
      </ul>
      <t-button class="eia-examples__chat" variant="outline" size="small" @click="router.push('/platform/creatChat')">
        <template #icon><t-icon name="chat" size="14px" /></template>
        {{ t('espaceIa.productions.newChat') }}
      </t-button>
    </EspaceIaGuide>
  </div>
</template>

<script setup lang="ts">
/**
 * Productions : rappel « à relire par une personne », environnement d'exécution
 * absent (GET /sandbox-configs vide : aucun fichier ne peut être produit) et exemples de demandes à copier.
 */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import EspaceIaGuide from './EspaceIaGuide.vue'
import { PRODUCTION_EXAMPLES, examplePrompt, type ProductionExample } from './productionExamples'
import { useWorkspaceReadiness } from './useWorkspaceReadiness'

const { t, locale } = useI18n()
const router = useRouter()
const uiStore = useUIStore()
const authStore = useAuthStore()
const isAdmin = computed(() => authStore.canAccessAllTenants || authStore.hasRole('admin'))
const { readiness } = useWorkspaceReadiness(['sandbox'])

async function copy(example: ProductionExample) {
  try {
    await navigator.clipboard.writeText(examplePrompt(example, locale.value))
    MessagePlugin.success(t('espaceIa.productions.copied'))
  } catch {
    MessagePlugin.warning(t('espaceIa.productions.copyFailed'))
  }
}
</script>

<style scoped lang="less">
.eia-productions { display: flex; flex-direction: column; min-width: 0; }

.eia-review,
.eia-nosandbox {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: 8px;
  margin: 0 0 10px;
  padding: 10px 12px;
  border-radius: var(--app-radius-md);
  font-size: var(--app-text-sm);
  line-height: 18px;

  > .t-icon { flex-shrink: 0; margin-top: 1px; }
  > span { flex: 1 1 220px; min-width: 0; }
}

.eia-review {
  border: 1px solid color-mix(in srgb, var(--td-brand-color) 40%, transparent);
  background: color-mix(in srgb, var(--td-brand-color) 10%, var(--td-bg-color-container));
  color: var(--td-text-color-primary);

  > .t-icon { color: var(--td-brand-color); }
}

.eia-nosandbox {
  border: 1px solid var(--td-component-stroke);
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-secondary);
}

.eia-nosandbox__action { min-height: 32px; margin-left: auto; }

.eia-examples {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 240px), 1fr));
  gap: 10px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.eia-example {
  display: flex;
  gap: 10px;
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-container);
}

.eia-example__badge {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: var(--app-radius-sm);
  background: color-mix(in srgb, var(--td-brand-color) 14%, transparent);
  color: var(--td-brand-color);
}

.eia-example__text { display: flex; flex-direction: column; align-items: flex-start; gap: 4px; min-width: 0; }

.eia-example__title {
  margin: 0;
  color: var(--td-text-color-primary);
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 20px;
}

.eia-example__desc {
  margin: 0;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-sm);
  line-height: 18px;
}

.eia-example__copy { min-height: 32px; margin-left: -8px; }
.eia-examples__chat { align-self: flex-start; min-height: 32px; }
</style>
