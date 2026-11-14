<template>
  <!-- Les classes racine restent : menu.vue les cible en :deep() pour afficher le filtre au survol. -->
  <div class="session-source-filter gs-ui" :class="{
    'session-source-filter--inline': inline,
    'session-source-filter--emphasized': emphasized,
    'min-w-0 max-w-full': inline,
    'pb-1.5 pt-0.5': !inline,
  }">
    <DropdownMenu v-model:open="open">
      <DropdownMenuTrigger as-child>
        <Button variant="ghost" @click.stop
          class="font-normal"
          :class="inline
            ? 'h-auto max-w-full justify-end gap-0.5 rounded-none p-0 text-muted-foreground/70 hover:bg-transparent hover:text-muted-foreground aria-expanded:text-muted-foreground has-[>svg]:px-0 dark:hover:bg-transparent'
            : 'h-auto min-h-7 w-full justify-between gap-2 rounded-sm py-1 pl-3.5 pr-2.5 text-left text-muted-foreground hover:text-foreground aria-expanded:bg-accent aria-expanded:text-foreground'">
          <span class="inline-flex min-w-0 items-center" :class="inline ? 'flex-[0_1_auto] gap-1' : 'flex-[1_1_auto] gap-[5px]'">
            <img v-if="currentOption?.logo" :src="currentOption.logo" :alt="currentOption.label"
              class="flex-none object-contain" :class="inline ? 'size-3 opacity-70' : 'size-3.5 opacity-80'" />
            <AppIcon v-else :name="iconFor(currentOption)" class="flex-none text-muted-foreground" :size="inline ? 13 : 14" />
            <span class="truncate tracking-[0.01em]" :class="inline ? 'text-xs font-semibold leading-4' : 'text-[13px] font-medium leading-[18px]'"
              :title="currentOption?.label">{{ currentOption?.label }}</span>
          </span>
          <ChevronDownIcon class="flex-none text-muted-foreground transition-transform duration-200"
            :class="[inline ? 'size-2.5 opacity-85' : 'size-3', { 'rotate-180': open }]" aria-hidden="true" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent :align="inline ? 'end' : 'start'" class="gs-ui min-w-[108px] max-w-[calc(100vw-16px)]">
        <DropdownMenuRadioGroup :model-value="current" @update:model-value="(value) => handleSelect(String(value))">
          <DropdownMenuRadioItem v-for="item in sources" :key="item.value" :value="item.value"
            class="gap-2 pl-2 pr-8 data-[state=checked]:bg-accent/60">
            <template #indicator-icon>
              <CheckIcon class="size-3.5 text-primary" />
            </template>
            <img v-if="item.logo" :src="item.logo" :alt="item.label" class="size-3.5 flex-none object-contain opacity-80" />
            <AppIcon v-else :name="iconFor(item)" class="flex-none text-muted-foreground" :size="14" />
            <span class="truncate text-[13px] font-medium" :title="item.label">{{ item.label }}</span>
          </DropdownMenuRadioItem>
        </DropdownMenuRadioGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>

<script setup lang="ts">
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { CheckIcon, ChevronDownIcon } from '@lucide/vue'
import { computed, ref } from 'vue'
import { DEFAULT_SESSION_BUCKET_KEY } from './sessionSidebarSourceFilter'

interface SourceItem {
  value: string
  label: string
  logo?: string
}

const props = defineProps<{
  sources: SourceItem[]
  current: string
  /** 列表顶部的轻量文字触发器（无图标，右对齐） */
  inline?: boolean
  /** 非默认来源时始终显示（便于切回网页对话） */
  emphasized?: boolean
}>()

const emit = defineEmits<{
  (e: 'select', value: string): void
}>()

const open = ref(false)

const currentOption = computed(() =>
  props.sources.find((item) => item.value === props.current) ?? props.sources[0],
)

const iconFor = (item: SourceItem | undefined): string => {
  if (!item) return 'chat'
  if (item.value === DEFAULT_SESSION_BUCKET_KEY) return 'chat'
  if (item.value === 'api') return 'server'
  if (item.value.startsWith('embed:')) return 'code'
  return 'link'
}

const handleSelect = (value: string): void => {
  open.value = false
  if (value === props.current) return
  emit('select', value)
}
</script>
