<template>
  <EspaceIaGuide :title="t('espaceIa.toolbox.title')" :intro="t('espaceIa.toolbox.intro')"
    icon="tools" storage-key="toolbox">
    <ul class="eia-caps">
      <li v-for="cap in capabilities" :key="cap.key" class="eia-cap">
        <span class="eia-cap__badge" aria-hidden="true"><AppIcon :name="cap.icon" :size="16" /></span>
        <div class="eia-cap__text">
          <div class="eia-cap__head">
            <h4 class="eia-cap__title">{{ t(`espaceIa.toolbox.capabilities.${cap.key}.title`) }}</h4>
            <span class="eia-state" :class="`is-${cap.state}`">{{ t(`espaceIa.states.${cap.state}`) }}</span>
          </div>
          <p class="eia-cap__desc">{{ t(`espaceIa.toolbox.capabilities.${cap.key}.desc`) }}</p>
          <template v-if="cap.state === 'setup'">
            <Button variant="ghost" size="sm" v-if="cap.setup && canSetup(cap.setup)" @click="openSetup(cap.setup)" class="eia-cap__action text-primary hover:text-primary">
              {{ t(`espaceIa.setupLinks.${cap.setup}`) }}
            </Button>
          </template>
        </div>
      </li>
    </ul>
    <template v-if="sections.length">
      <h4 class="eia-advanced">{{ t('espaceIa.toolbox.advanced') }}</h4>
      <ul class="eia-sections">
        <li v-for="section in sections" :key="section">{{ t(`espaceIa.toolbox.sections.${section}`) }}</li>
      </ul>
    </template>
  </EspaceIaGuide>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import AppIcon from '@/components/gs/AppIcon.vue'
/**
 * Boîte à outils expliquée simplement : ce que les agents savent faire et ce qui reste à mettre
 * en place, d'après les réponses de l'API (workspaceReadiness.ts), puis les onglets avancés réellement affichés.
 */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import type { ToolboxSection } from '@/config/toolbox'
import EspaceIaGuide from './EspaceIaGuide.vue'
import { agentCapabilities, type AgentCapability, type WorkspaceReadiness } from './workspaceReadiness'

const props = defineProps<{ readiness: WorkspaceReadiness; sections: ToolboxSection[] }>()

const { t } = useI18n()
const router = useRouter()
const uiStore = useUIStore()
const authStore = useAuthStore()
const capabilities = computed(() => agentCapabilities(props.readiness))

type Setup = NonNullable<AgentCapability['setup']>
// Les réglages de la recherche web et de l'environnement d'exécution sont réservés aux administrateurs.
const canSetup = (setup: Setup) => setup === 'knowledgeBases'
  || authStore.canAccessAllTenants || authStore.hasRole('admin')

function openSetup(setup: Setup) {
  if (setup === 'knowledgeBases') void router.push('/platform/knowledge-bases')
  else uiStore.openSettings(setup)
}
</script>

<style scoped lang="less">
.eia-caps {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 250px), 1fr));
  gap: 10px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.eia-cap {
  display: flex;
  gap: 10px;
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-container);
}

.eia-cap__badge {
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

.eia-cap__text { display: flex; flex-direction: column; align-items: flex-start; gap: 4px; min-width: 0; }
.eia-cap__head { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; }

.eia-cap__title {
  margin: 0;
  color: var(--td-text-color-primary);
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 20px;
}

.eia-state {
  padding: 0 6px;
  border-radius: var(--app-radius-pill);
  font-size: var(--app-text-xs);
  line-height: 18px;
  white-space: nowrap;

  &.is-ready { background: color-mix(in srgb, var(--td-success-color) 14%, transparent); color: var(--td-success-color); }
  &.is-setup { background: color-mix(in srgb, var(--td-warning-color) 14%, transparent); color: var(--td-warning-color); }
  &.is-unknown { background: var(--td-bg-color-secondarycontainer); color: var(--td-text-color-secondary); }
}

.eia-cap__desc {
  margin: 0;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-sm);
  line-height: 18px;
}

.eia-cap__action { min-height: 32px; margin-left: -8px; }

.eia-advanced {
  margin: 4px 0 0;
  color: var(--td-text-color-primary);
  font-size: var(--app-text-sm);
  font-weight: 600;
}

.eia-sections {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin: 0;
  padding-left: 18px;
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-sm);
  line-height: 18px;
}
</style>
