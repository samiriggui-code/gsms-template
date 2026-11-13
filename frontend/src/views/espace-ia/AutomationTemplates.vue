<template>
  <EspaceIaGuide :title="t('espaceIa.automations.title')" :intro="t('espaceIa.automations.intro')"
    icon="lightbulb" storage-key="automations">
    <ul class="eia-templates">
      <li v-for="item in cards" :key="item.template.id" class="eia-template">
        <div class="eia-template__head">
          <span class="eia-template__badge" aria-hidden="true"><AppIcon :name="item.template.icon" :size="16" /></span>
          <div class="eia-template__titles">
            <h4 class="eia-template__name">{{ item.draft.name }}</h4>
            <span class="eia-template__tags">
              <span class="eia-tag">{{ t(`espaceIa.automations.templates.${item.template.id}.tag`) }}</span>
              <span class="eia-tag eia-tag--ro">
                <AppIcon name="lock-on" :size="12" aria-hidden="true" />{{ t('espaceIa.automations.readOnly') }}
              </span>
            </span>
          </div>
        </div>
        <p class="eia-template__desc">{{ item.draft.description }}</p>
        <p v-if="item.needs" class="eia-template__meta">{{ t('espaceIa.automations.uses', { needs: item.needs }) }}</p>
        <div v-if="!item.availability.usable" class="eia-template__warn" role="note">
          <AppIcon name="error-circle" :size="14" aria-hidden="true" />
          <span>
            {{ t('espaceIa.automations.missingNeeds', { needs: item.missing }) }}
            <button v-for="need in item.availability.missing.filter(canSetup)" :key="need" type="button" class="eia-template__setup"
              @click="openSetup(need)">
              {{ t(`espaceIa.setupLinks.${SETUP_BY_NEED[need]}`) }}
            </button>
          </span>
        </div>
        <p v-else-if="item.limited" class="eia-template__hint" role="note">
          <AppIcon name="info-circle" :size="14" aria-hidden="true" />
          {{ t('espaceIa.automations.limited', { needs: item.limited }) }}
        </p>
        <Button variant="outline" size="sm" :disabled="!item.availability.usable" @click="emit('use', item.draft)" class="eia-template__use">
          {{ t('espaceIa.automations.use') }}
        </Button>
      </li>
    </ul>
    <p class="eia-templates__result">{{ t('espaceIa.automations.result') }}</p>
  </EspaceIaGuide>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import AppIcon from '@/components/gs/AppIcon.vue'
/** Modèles d'automatisations (automationTemplates.ts) : préremplissent l'éditeur. */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useUIStore } from '@/stores/ui'
import { useAuthStore } from '@/stores/auth'
import type { AutomationInput } from '@/api/automation'
import EspaceIaGuide from './EspaceIaGuide.vue'
import { AUTOMATION_TEMPLATES, templateAvailability, templateDraft, type TemplateNeed } from './automationTemplates'
import { useWorkspaceReadiness } from './useWorkspaceReadiness'

const emit = defineEmits<{ use: [draft: AutomationInput] }>()
const { t, locale } = useI18n()
const { readiness } = useWorkspaceReadiness(['knowledge', 'webSearch'])

const needList = (needs: TemplateNeed[]) => needs.map((need) => t(`espaceIa.needs.${need}`)).join(', ')
// Ce qui manque, dit avec un article (« au moins une base de connaissances ») pour que le message nomme l'étape.
const missingList = (needs: TemplateNeed[]) => needs.map((need) => t(`espaceIa.missingNeeds.${need}`)).join(', ')

const router = useRouter()
const uiStore = useUIStore()
const authStore = useAuthStore()
// Comme dans ToolboxGuide : les réglages de la recherche web sont réservés aux administrateurs.
const canSetup = (need: TemplateNeed) => need === 'knowledge' || authStore.canAccessAllTenants || authStore.hasRole('admin')
const SETUP_BY_NEED = { knowledge: 'knowledgeBases', webSearch: 'websearch' } as const
function openSetup(need: TemplateNeed) {
  if (need === 'knowledge') void router.push('/platform/knowledge-bases')
  else uiStore.openSettings('websearch')
}

const cards = computed(() => AUTOMATION_TEMPLATES.map((template) => {
  const availability = templateAvailability(template, readiness)
  return {
    template,
    availability,
    draft: templateDraft(template, locale.value),
    needs: needList([...template.requires, ...template.optional]),
    limited: needList(availability.limited),
    missing: missingList(availability.missing),
  }
}))
</script>

<style scoped lang="less">
.eia-templates {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 260px), 1fr));
  gap: 10px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.eia-template {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  padding: 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  background: var(--td-bg-color-container);
}

.eia-template__head { display: flex; align-items: flex-start; gap: 10px; min-width: 0; }

.eia-template__badge {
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

.eia-template__titles { display: flex; flex-direction: column; gap: 4px; min-width: 0; }

.eia-template__name {
  margin: 0;
  color: var(--td-text-color-primary);
  font-size: var(--app-text-md);
  font-weight: 600;
  line-height: 20px;
  overflow-wrap: anywhere;
}

.eia-template__tags { display: flex; flex-wrap: wrap; gap: 4px; }

.eia-tag {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 1px 6px;
  border-radius: var(--app-radius-pill);
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-secondary);
  font-size: var(--app-text-xs);
  line-height: 16px;

  &--ro { background: color-mix(in srgb, var(--td-brand-color) 12%, transparent); color: var(--td-text-color-primary); }
}

.eia-template__desc,
.eia-template__meta,
.eia-template__warn,
.eia-template__hint,
.eia-templates__result {
  margin: 0;
  font-size: var(--app-text-sm);
  line-height: 18px;
}

.eia-template__desc { flex: 1; color: var(--td-text-color-secondary); }
.eia-template__meta { color: var(--td-text-color-placeholder); }

.eia-template__warn,
.eia-template__hint {
  display: flex;
  align-items: flex-start;
  gap: 6px;

  svg { flex-shrink: 0; margin-top: 2px; }
}

.eia-template__warn { color: var(--td-warning-color); }

.eia-template__setup {
  display: inline;
  margin-left: 4px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--td-brand-color);
  font: inherit;
  text-decoration: underline;
  cursor: pointer;

  &:focus-visible { outline: 2px solid var(--td-brand-color); outline-offset: 2px; }
}
.eia-template__hint { color: var(--td-text-color-secondary); }

.eia-template__use { align-self: flex-start; min-height: 32px; margin-top: 4px; }

.eia-templates__result { color: var(--td-text-color-placeholder); }
</style>
