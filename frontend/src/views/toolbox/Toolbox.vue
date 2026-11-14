<template>
  <main class="toolbox-page gs-ui flex h-full min-h-0 min-w-0 flex-1 flex-col px-7 pt-5 text-foreground max-[720px]:overflow-x-hidden max-[720px]:overflow-y-auto max-[720px]:px-4 max-[720px]:pt-4">
    <header class="mb-4 flex shrink-0 flex-col gap-1" style="--wails-draggable: drag">
      <div class="flex flex-wrap items-center gap-3" style="--wails-draggable: drag">
        <h1 class="m-0 mr-auto flex min-w-0 items-center gap-2.5 whitespace-nowrap text-2xl font-semibold tracking-tight text-foreground md:text-3xl" style="--wails-draggable: drag">
          <span class="inline-flex size-9 shrink-0 items-center justify-center rounded-lg border bg-card text-muted-foreground shadow-xs">
            <ResourceIcon type="toolbox" :size="18" />
          </span>
          {{ t('toolbox.title') }}
        </h1>
        <Button size="sm" v-if="selectedItem && 'action' in selectedItem" class="toolbox-action shrink-0" style="--wails-draggable: no-drag" @click="panel?.openAdd?.()">
          <Plus />{{ t(selectedItem.action) }}
        </Button>
      </div>
      <p class="m-0 text-sm text-muted-foreground" style="--wails-draggable: drag">
        {{ t(selectedItem?.description ?? 'toolbox.description') }}
        <GsTooltip v-if="selectedItem && 'help' in selectedItem" :content="t(selectedItem.help)" side="bottom">
          <button type="button" class="toolbox-help inline-flex size-5 cursor-help items-center justify-center rounded-sm align-middle text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            :aria-label="t(selectedItem.help)" style="--wails-draggable: no-drag">
            <CircleHelp class="size-4" aria-hidden="true" />
          </button>
        </GsTooltip>
      </p>
    </header>

    <template v-if="visibleItems.length">
      <!-- Barre commune des pages de ressources : onglets à gauche ; à droite, bascule Liste / Grille puis recherche.
           La recherche reste celle des panneaux, qu'ils envoient par Teleport dans #toolbox-toolbar. -->
      <GsResourceToolbar v-model:view="viewMode" :tab="selectedItem?.key" :tabs="tabs" :tabs-label="t('toolbox.title')"
        :show-view="hasViewMode" @update:tab="(value) => value && select(value as ToolboxSection)">
        <template #trailing>
          <div id="toolbox-toolbar" class="toolbox-toolbar flex min-w-0 items-center empty:hidden max-[720px]:flex-1" />
        </template>
      </GsResourceToolbar>

      <div v-if="selectedItem" class="toolbox-main min-h-0 flex-1 overflow-x-hidden overflow-y-auto pt-4 pb-8 max-[720px]:flex-none max-[720px]:overflow-visible">
        <!-- Ce que les agents savent faire (views/espace-ia) -->
        <ToolboxGuide :readiness="readiness" :sections="visibleKeys" />
        <div class="toolbox-panel">
          <SkillSettings v-if="selectedItem.key === 'skills'" ref="panel" :key="sandboxId"
            :initial-sandbox-id="sandboxId" :view="viewMode" @count="counts.skills = $event" />
          <McpSettings v-else-if="selectedItem.key === 'mcp'" ref="panel" :view="viewMode" @count="counts.mcp = $event" />
          <BrowserConnectionSettings v-else-if="selectedItem.key === 'browserconnection'" />
        </div>
      </div>
    </template>

    <section v-else class="toolbox-main min-h-0 flex-1 overflow-x-hidden overflow-y-auto pt-4 pb-8 max-[720px]:flex-none max-[720px]:overflow-visible">
      <ToolboxGuide :readiness="readiness" :sections="visibleKeys" />
      <EmptyState icon="tools" :title="t('toolbox.unavailable')" />
    </section>
  </main>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { CircleHelp, Plus } from '@lucide/vue'
import GsResourceToolbar from '@/components/gs/GsResourceToolbar.vue'
import { useResourceViewMode } from '@/composables/useResourceViewMode'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useBrowserConnectionStore } from '@/stores/browserConnection'
import { useDeploymentCapabilitiesStore } from '@/stores/deploymentCapabilities'
import { listSkillCatalog } from '@/api/skill'
import { listMCPServices } from '@/api/mcp-service'
import {
  TOOLBOX_ITEMS,
  canAccessToolboxSection,
  toolboxLocation,
  type ToolboxSection,
} from '@/config/toolbox'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import EmptyState from '@/components/EmptyState.vue'
import SkillSettings from '@/views/settings/SkillSettings.vue'
import McpSettings from '@/views/settings/McpSettings.vue'
import BrowserConnectionSettings from '@/views/settings/BrowserConnectionSettings.vue'
import ToolboxGuide from '@/views/espace-ia/ToolboxGuide.vue'
import { useWorkspaceReadiness } from '@/views/espace-ia/useWorkspaceReadiness'
import { toolboxSectionWorks } from '@/views/espace-ia/workspaceReadiness'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const authStore = useAuthStore()
const browserConnection = useBrowserConnectionStore()
const capabilities = useDeploymentCapabilitiesStore()
const { readiness } = useWorkspaceReadiness()
const panel = ref<{ openAdd?: () => void } | null>(null)
const counts = reactive<Partial<Record<ToolboxSection, number>>>({})
const requestedSection = computed(() => typeof route.params.section === 'string' ? route.params.section : '')
const sandboxId = computed(() => typeof route.query.sandboxId === 'string' ? route.query.sandboxId : '')
const visibleItems = computed(() => TOOLBOX_ITEMS.filter((item) => canAccessToolboxSection(item.key, {
  currentTenantRole: authStore.currentTenantRole,
  canAccessAllTenants: authStore.canAccessAllTenants,
  hasRole: (role) => authStore.hasRole(role),
  isSupported: (capability) => capabilities.isSupported(capability),
  // Onglets qui ne peuvent pas marcher ici d'après l'API (aucun environnement d'exécution, navigateur non proposé).
}) && toolboxSectionWorks(item.key, readiness)))
const selectedItem = computed(() => visibleItems.value.find((item) => item.key === requestedSection.value))
const visibleKeys = computed(() => visibleItems.value.map((item) => item.key))

const browserStatus = computed(() => {
  if (!browserConnection.loaded || !browserConnection.enabled) return ''
  if (browserConnection.connected) return 'connected'
  return browserConnection.device ? 'offline' : 'notPaired'
})

// Onglets de la barre : nombre de compétences et de serveurs MCP, état de la connexion navigateur dans le libellé.
const tabs = computed(() => visibleItems.value.map((item) => {
  const label = t(item.title)
  if (item.key === 'browserconnection') {
    return { value: item.key, label: browserStatus.value ? `${label} · ${t(`localBrowser.${browserStatus.value}`)}` : label }
  }
  return { value: item.key, label, count: counts[item.key] }
}))

// Liste / Grille pour les onglets qui affichent des cartes (compétences, serveurs MCP), mémorisé pour la boîte à outils.
const viewMode = useResourceViewMode('toolbox', 'grid')
const hasViewMode = computed(() => selectedItem.value?.key === 'skills' || selectedItem.value?.key === 'mcp')

const select = (section: ToolboxSection) => {
  if (section === requestedSection.value) return
  void router.replace(toolboxLocation(section))
}

// The bare /toolbox URL, and tools lost to a role or workspace switch, land on
// the first tool the user can still open.
watch([selectedItem, visibleItems], () => {
  const fallback = visibleItems.value[0]
  if (!selectedItem.value && fallback) void router.replace(toolboxLocation(fallback.key))
}, { immediate: true })

// Tab badges for tools that are not open; the open panel keeps its own badge current.
const summaries: Record<ToolboxSection, () => Promise<void>> = {
  skills: async () => { counts.skills = (await listSkillCatalog())?.data?.length ?? 0 },
  mcp: async () => { counts.mcp = (await listMCPServices()).length },
  browserconnection: async () => { if (!browserConnection.loaded) await browserConnection.refresh() },
}
watch(() => visibleItems.value.map((item) => item.key), (keys, previous = []) => {
  for (const key of keys) {
    if (!previous.includes(key)) summaries[key]().catch(() => {})
  }
}, { immediate: true })
</script>

<style scoped>
.toolbox-toolbar :deep([data-slot=input-group]) { width: 16rem; max-width: 100%; }
@media (max-width: 720px) { .toolbox-toolbar :deep([data-slot=input-group]) { width: 100%; } }
/* Les panneaux viennent de la fenêtre Paramètres : ici l'onglet et l'en-tête portent déjà leur titre. */
.toolbox-panel > :deep(* > .section-header) { display: none; }
</style>
