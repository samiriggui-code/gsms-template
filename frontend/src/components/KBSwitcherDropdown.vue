<template>
  <DropdownMenu v-model:open="open">
    <DropdownMenuTrigger as-child>
      <slot />
    </DropdownMenuTrigger>
    <DropdownMenuContent align="start"
      class="gs-ui flex max-h-[min(60vh,420px)] min-w-[220px] max-w-[320px] flex-col gap-px p-1.5">
      <DropdownMenuItem
        v-for="item in sortedList"
        :key="item.id"
        class="gap-2 px-2.5 py-1.5"
        :class="{ 'bg-primary/10 text-primary focus:bg-primary/10 focus:text-primary': item.id === currentKbId }"
        @select="(event: Event) => handleSelect(item.id, event)"
      >
        <AppIcon
          :name="iconFor(item.type)"
          class="shrink-0"
          :class="item.id === currentKbId ? 'text-primary' : 'text-muted-foreground'"
          :size="16"
        />
        <span class="min-w-0 flex-1 truncate" :title="item.name">{{ item.name }}</span>
        <AppIcon
          v-if="item.id === currentKbId"
          name="check"
          class="shrink-0 text-primary"
          :size="14"
        />
      </DropdownMenuItem>
      <div v-if="!sortedList.length" class="p-4 text-center text-xs text-muted-foreground">
        {{ t('common.noData') }}
      </div>
    </DropdownMenuContent>
  </DropdownMenu>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { useI18n } from 'vue-i18n'

interface KBEntry {
  id: string
  name: string
  type?: string
}

const props = defineProps<{
  kbList: KBEntry[]
  currentKbId: string
}>()

const emit = defineEmits<{
  (e: 'select', kbId: string): void
}>()

const { t } = useI18n()
const open = ref(false)

// Sort the list with the current KB pinned to the top so users always
// see "where they are" without scrolling. The rest preserves the
// caller's order (typically "mine first, then shared"); we don't
// re-sort alphabetically because that loses the recency / share-source
// signal embedded in the input order.
const sortedList = computed<KBEntry[]>(() => {
  const all = props.kbList || []
  const current = all.find((kb) => kb.id === props.currentKbId)
  if (!current) return all
  return [current, ...all.filter((kb) => kb.id !== props.currentKbId)]
})

const iconFor = (type?: string): string => {
  if (type === 'faq') return 'chat-bubble-help'
  return 'folder'
}

// La base courante ne se re-sélectionne pas : le menu reste ouvert, comme avant.
const handleSelect = (id: string, event?: Event): void => {
  if (id === props.currentKbId) {
    event?.preventDefault()
    return
  }
  open.value = false
  emit('select', id)
}
</script>
