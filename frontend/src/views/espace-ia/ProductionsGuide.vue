<template>
  <div class="eia-productions gs-ui">
    <p class="eia-review" role="note">
      <AppIcon name="error-circle" :size="16" aria-hidden="true" />
      <span>{{ t('espaceIa.productions.reviewBanner') }}</span>
    </p>
    <Alert v-if="readiness.sandbox === false" class="eia-nosandbox mb-2.5 bg-muted text-muted-foreground" role="note">
      <Info aria-hidden="true" />
      <AlertDescription class="flex flex-wrap items-center gap-x-2 gap-y-1 text-muted-foreground">
        <span class="min-w-0 flex-[1_1_220px]">{{ t('espaceIa.productions.noSandbox') }}</span>
        <Button v-if="isAdmin" variant="ghost" size="sm" class="ml-auto min-h-8 text-primary hover:text-primary"
          @click="uiStore.openSettings('sandbox')">
          {{ t('espaceIa.setupLinks.sandbox') }}
        </Button>
      </AlertDescription>
    </Alert>
    <EspaceIaGuide :title="t('espaceIa.productions.examplesTitle')"
      :intro="t('espaceIa.productions.examplesIntro')" icon="lightbulb" storage-key="productions">
      <ul class="eia-examples">
        <li v-for="example in PRODUCTION_EXAMPLES" :key="example.id" class="eia-example">
          <span class="eia-example__badge" aria-hidden="true"><AppIcon :name="example.icon" :size="16" /></span>
          <div class="eia-example__text">
            <h4 class="eia-example__title">{{ t(`espaceIa.productions.examples.${example.id}.title`) }}</h4>
            <p class="eia-example__desc">{{ t(`espaceIa.productions.examples.${example.id}.desc`) }}</p>
            <Button variant="ghost" size="sm" @click="copy(example)" class="eia-example__copy text-primary hover:text-primary"><AppIcon name="copy" :size="14" />
              
              {{ t('espaceIa.productions.copy') }}
            </Button>
          </div>
        </li>
      </ul>
      <Button variant="outline" size="sm" @click="router.push('/platform/creatChat')" class="eia-examples__chat"><AppIcon name="chat" :size="14" />
        
        {{ t('espaceIa.productions.newChat') }}
      </Button>
    </EspaceIaGuide>
  </div>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Info } from '@lucide/vue'
import { toast } from 'vue-sonner'
import AppIcon from '@/components/gs/AppIcon.vue'
/**
 * Productions : rappel « à relire par une personne », environnement d'exécution
 * absent (GET /sandbox-configs vide : aucun fichier ne peut être produit) et exemples de demandes à copier.
 */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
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
    toast.success(t('espaceIa.productions.copied'))
  } catch {
    toast.warning(t('espaceIa.productions.copyFailed'))
  }
}
</script>

<style scoped lang="less">
.eia-productions { display: flex; flex-direction: column; min-width: 0; }

.eia-review {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: 8px;
  margin: 0 0 10px;
  padding: 10px 12px;
  border-radius: var(--app-radius-md);
  font-size: var(--app-text-sm);
  line-height: 18px;

  > svg { flex-shrink: 0; margin-top: 1px; }
  > span { flex: 1 1 220px; min-width: 0; }
}

.eia-review {
  border: 1px solid color-mix(in srgb, var(--primary) 40%, transparent);
  background: color-mix(in srgb, var(--primary) 10%, var(--card));
  color: var(--foreground);

  > svg { color: var(--primary); }
}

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
  border: 1px solid var(--border);
  border-radius: var(--app-radius-md);
  background: var(--card);
}

.eia-example__badge {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: var(--app-radius-sm);
  background: color-mix(in srgb, var(--primary) 14%, transparent);
  color: var(--primary);
}

.eia-example__text { display: flex; flex-direction: column; align-items: flex-start; gap: 4px; min-width: 0; }

.eia-example__title {
  margin: 0;
  color: var(--foreground);
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 20px;
}

.eia-example__desc {
  margin: 0;
  color: var(--muted-foreground);
  font-size: var(--app-text-sm);
  line-height: 18px;
}

.eia-example__copy { min-height: 32px; margin-left: -8px; }
.eia-examples__chat { align-self: flex-start; min-height: 32px; }
</style>
