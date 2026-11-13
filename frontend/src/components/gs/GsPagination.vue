<script setup lang="ts">
/**
 * Pagination simple « Page X sur Y » + précédent / suivant, à la place de la t-pagination de TDesign.
 * v-model:page (à partir de 1) ; total et pageSize donnent le nombre de pages. Rien n'est affiché sur une seule page.
 */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronLeftIcon, ChevronRightIcon } from '@lucide/vue'
import { Button } from '@/components/ui/button'

const props = withDefaults(defineProps<{ total: number; pageSize: number; disabled?: boolean }>(), { disabled: false })
const page = defineModel<number>('page', { default: 1 })
const emit = defineEmits<{ change: [page: number] }>()
const { t } = useI18n()

const pages = computed(() => Math.max(1, Math.ceil((props.total || 0) / (props.pageSize || 1))))
const go = (n: number) => {
  const next = Math.min(Math.max(1, n), pages.value)
  if (next === page.value) return
  page.value = next
  emit('change', next)
}
</script>

<template>
  <div v-if="pages > 1" class="flex items-center justify-end gap-2">
    <span class="text-sm text-muted-foreground">{{ t('pilotage.pageOf', { page, pages }) }}</span>
    <Button variant="outline" size="icon-sm" :disabled="disabled || page <= 1" :aria-label="t('pilotage.previous')"
      @click="go(page - 1)">
      <ChevronLeftIcon />
    </Button>
    <Button variant="outline" size="icon-sm" :disabled="disabled || page >= pages" :aria-label="t('pilotage.next')"
      @click="go(page + 1)">
      <ChevronRightIcon />
    </Button>
  </div>
</template>
