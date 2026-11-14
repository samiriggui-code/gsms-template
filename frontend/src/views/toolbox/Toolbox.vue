<template>
  <main class="toolbox-page gs-ui flex h-full min-h-0 min-w-0 flex-1 flex-col px-7 pt-5 text-foreground max-[720px]:overflow-x-hidden max-[720px]:overflow-y-auto max-[720px]:px-4 max-[720px]:pt-4">
    <header class="mb-3 flex shrink-0 flex-col gap-1" style="--wails-draggable: drag">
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
      </p>
    </header>

    <template v-if="visibleItems.length">
      <div class="toolbox-tabbar flex shrink-0 items-center gap-4 border-b max-md:flex-wrap">
        <div class="flex min-w-0 flex-1 gap-6 overflow-x-auto [scrollbar-width:none] max-md:basis-full max-md:gap-5" role="tablist" :aria-label="t('toolbox.title')">
          <button v-for="item in visibleItems" :key="item.key" type="button" role="tab"
            class="toolbox-tab relative -mb-px inline-flex h-11 shrink-0 cursor-pointer items-center gap-1.5 border-0 border-b-2 border-transparent bg-transparent px-0.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground focus-visible:rounded-sm focus-visible:outline-2 focus-visible:outline-ring aria-selected:border-primary aria-selected:text-foreground [&_svg]:size-4"
            :aria-selected="selectedItem?.key === item.key" @click="select(item.key)">
            <BrowserIcon v-if="item.key === 'browserconnection'" width="16" height="16" />
            <AppIcon v-else :name="item.icon" :size="16" />
            <span>{{ t(item.title) }}</span>
            <span v-if="item.key === 'browserconnection' && browserStatus" class="inline-flex items-center gap-1 text-xs font-normal"
              :class="browserStatus === 'connected' ? 'text-success' : browserStatus === 'offline' ? 'text-warning' : 'text-muted-foreground'">
              <i class="size-1.5 rounded-full bg-current" aria-hidden="true" />{{ t(`localBrowser.${browserStatus}`) }}
            </span>
            <span v-else-if="item.key !== 'browserconnection' && counts[item.key] !== undefined"
              class="min-w-5 rounded-full bg-muted px-1.5 text-center text-xs leading-5 font-medium tabular-nums text-muted-foreground">{{ counts[item.key] }}</span>
          </button>
        </div>
        <!-- 面板通过 Teleport 把搜索框放到标签栏右侧 -->
        <div id="toolbox-toolbar" class="toolbox-toolbar flex shrink-0 items-center max-md:w-full max-md:py-2 max-md:empty:hidden" />
      </div>

      <section v-if="selectedItem" class="toolbox-main min-h-0 flex-1 overflow-x-hidden overflow-y-auto pt-4 pb-8 max-[720px]:flex-none max-[720px]:overflow-visible" role="tabpanel">
        <!-- Ce que les agents savent faire (views/espace-ia) -->
        <ToolboxGuide :readiness="readiness" :sections="visibleKeys" />
        <div class="toolbox-panel">
          <McpSettings v-if="selectedItem.key === 'mcp'" ref="panel" @count="counts.mcp = $event" />
          <BrowserConnectionSettings v-else-if="selectedItem.key === 'browserconnection'" />
        </div>
      </section>
    </template>

    <section v-else class="toolbox-main min-h-0 flex-1 overflow-x-hidden overflow-y-auto pt-4 pb-8 max-[720px]:flex-none max-[720px]:overflow-visible">
      <ToolboxGuide :readiness="readiness" :sections="visibleKeys" />
      <EmptyState icon="tools" :title="t('toolbox.unavailable')" />
    </section>
  </main>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Plus } from '@lucide/vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useBrowserConnectionStore } from '@/stores/browserConnection'
import { useDeploymentCapabilitiesStore } from '@/stores/deploymentCapabilities'
import { listMCPServices } from '@/api/mcp-service'
import {
  TOOLBOX_ITEMS,
  canAccessToolboxSection,
  toolboxLocation,
  type ToolboxSection,
} from '@/config/toolbox'
import ResourceIcon from '@/components/icons/ResourceIcon.vue'
import BrowserIcon from '@/components/icons/BrowserIcon.vue'
import EmptyState from '@/components/EmptyState.vue'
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
.toolbox-toolbar :deep([data-slot=input-group]) { width: 240px; }
@media (max-width: 768px) { .toolbox-toolbar :deep([data-slot=input-group]) { width: 100%; } }
/* Les panneaux viennent de la fenêtre Paramètres : ici l'onglet et l'en-tête portent déjà leur titre. */
.toolbox-panel > :deep(* > .section-header) { display: none; }
</style>
