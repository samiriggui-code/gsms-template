<template>
  <!-- Onglets shadcn (reka) : flèches, Début/Fin et tabindex itinérant sont gérés par TabsList. -->
  <Tabs ref="bar" class="contents" activation-mode="automatic" :model-value="activeId || PARENT_TAB"
    @update:model-value="onSelect">
    <TabsList
      class="child-agent-tabs gs-ui flex h-auto min-w-0 shrink-0 items-center justify-start gap-1 rounded-none bg-transparent text-inherit"
      :class="headerMode ? 'in-header w-auto flex-1 p-0' : 'w-auto border-b border-border px-3 py-1.5'"
      :aria-label="t('agentStream.collaboration.tabs')">
      <TabsTrigger :value="PARENT_TAB"
        class="child-agent-tab-parent group/parent h-auto flex-none shrink-0 gap-[7px] rounded-sm border-0 font-normal leading-[1.4] shadow-none data-[state=active]:shadow-none dark:data-[state=active]:border-transparent"
        :class="headerMode
          ? 'relative mr-2 gap-1 p-0 text-[13px] text-foreground data-[state=active]:bg-transparent dark:data-[state=active]:bg-transparent'
          : 'px-2.5 py-[7px] text-sm text-muted-foreground hover:bg-accent data-[state=active]:bg-muted data-[state=active]:text-foreground dark:data-[state=active]:bg-muted'">
        <span v-if="attention" class="child-agent-tab-dot waiting" :class="{ 'absolute right-0 top-0': headerMode }"
          :title="t('agentStream.collaboration.status.waiting')" />
        <slot name="parent">{{ t('agentStream.collaboration.mainConversation') }}</slot>
      </TabsTrigger>
      <slot name="beside" />
      <div class="child-agent-tabs-scroll flex min-w-0 items-center gap-1 overflow-x-auto">
        <div v-for="tab in tabs" :key="tab.id"
          class="group flex shrink-0 items-center transition-colors hover:bg-accent"
          :class="[headerMode ? 'rounded-md' : 'rounded-sm', { 'bg-muted': activeId === tab.id }]">
          <TabsTrigger :value="tab.id"
            class="h-auto flex-none shrink-0 gap-[7px] rounded-sm border-0 font-normal leading-[1.4] text-muted-foreground shadow-none group-hover:text-foreground data-[state=active]:bg-transparent data-[state=active]:text-foreground data-[state=active]:shadow-none dark:data-[state=active]:border-transparent dark:data-[state=active]:bg-transparent"
            :class="headerMode ? 'h-7 py-0 pl-2.5 pr-1 text-[13px]' : 'px-2.5 py-[7px] text-sm'"
            :title="`${tab.task.displayName} · ${t(`agentStream.collaboration.status.${tab.task.status}`)}`">
            <span class="child-agent-tab-dot" :class="tab.task.status" aria-hidden="true" />
            <span class="child-agent-tab-name truncate" :class="[headerMode ? 'max-w-[130px]' : 'max-w-40', { 'is-running': tab.task.status === 'running' }]">{{ tab.task.displayName || t('agentStream.collaboration.unnamed') }}</span>
          </TabsTrigger>
          <Button variant="ghost" size="icon-xs"
            class="size-[22px] rounded-sm text-muted-foreground opacity-0 transition-opacity hover:bg-transparent hover:text-foreground focus-visible:opacity-100 group-hover:opacity-100 dark:hover:bg-transparent"
            :class="[headerMode ? 'mr-[3px]' : 'mr-[5px]', { 'opacity-100': activeId === tab.id }]"
            :aria-label="`${t('common.close')} ${tab.task.displayName}`"
            @click="closeTab(tab.id)"><AppIcon name="close" /></Button>
        </div>
      </div>
    </TabsList>
  </Tabs>
</template>
<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import type { CollaborationTaskView } from '@/utils/collaborationDisplay'
const props = defineProps<{ tabs: Array<{ id: string; task: CollaborationTaskView }>; activeId: string; attention?: boolean; headerMode?: boolean }>()
const emit = defineEmits<{ select: [id: string]; close: [id: string] }>()
const { t } = useI18n()
// Valeur de l'onglet « conversation principale » (activeId vide côté parent).
const PARENT_TAB = '__parent__'
const bar = ref<InstanceType<typeof Tabs> | null>(null)
const root = () => (bar.value?.$el as HTMLElement | undefined) ?? null
function onSelect(value: string | number) {
  // Émis même si l'onglet est déjà actif (le panneau Assistant ferme alors son historique).
  emit('select', value === PARENT_TAB ? '' : String(value))
}
function closeTab(id: string) {
  emit('close', id)
  void nextTick(() => root()?.querySelector<HTMLButtonElement>('[aria-selected="true"]')?.focus())
}
watch(() => props.activeId, () => nextTick(() => {
  if (props.activeId) root()?.querySelector('.child-agent-tabs-scroll [aria-selected="true"]')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}))
</script>
<style scoped lang="less">
.child-agent-tabs-scroll { scrollbar-width: none; }
.child-agent-tabs-scroll::-webkit-scrollbar { display: none; }
.child-agent-tab-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--muted-foreground); flex-shrink: 0; }
.child-agent-tab-dot.running { background: var(--primary); animation: child-tab-pulse 1.6s ease-out infinite; }
.child-agent-tab-dot.succeeded { background: var(--success); }
.child-agent-tab-name.is-running {
  background: linear-gradient(90deg, currentColor 30%, var(--muted-foreground) 50%, currentColor 70%) 0 0 / 300% 100%;
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: child-tab-shimmer 2.4s linear infinite;
}
@keyframes child-tab-pulse {
  0% { box-shadow: 0 0 0 0 color-mix(in srgb, var(--primary) 45%, transparent); }
  100% { box-shadow: 0 0 0 5px transparent; }
}
@keyframes child-tab-shimmer {
  from { background-position: 100% 0; }
  to { background-position: 0 0; }
}
@media (prefers-reduced-motion: reduce) {
  .child-agent-tab-dot.running, .child-agent-tab-name.is-running { animation: none; }
  .child-agent-tab-name.is-running { background: none; -webkit-text-fill-color: currentColor; }
}
.child-agent-tab-dot.waiting, .child-agent-tab-dot.needs_attention { background: var(--warning); }
.child-agent-tab-dot.failed { background: var(--destructive); }
</style>
