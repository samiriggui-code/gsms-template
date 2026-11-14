<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button variant="ghost" size="icon-sm" class="size-7 shrink-0 rounded-sm text-muted-foreground hover:text-foreground aria-expanded:bg-accent aria-expanded:text-foreground"
        :aria-label="t('assistant.context.currentPage')" :title="t('assistant.context.currentPage')"
        aria-haspopup="dialog" :aria-expanded="open" @keydown.esc="open = false">
        <PlusIcon :stroke-width="1.8" aria-hidden="true" />
      </Button>
    </PopoverTrigger>
    <PopoverContent side="top" align="start" class="gs-ui w-auto p-2">
      <div class="w-[300px] max-w-[calc(100vw-40px)]" role="dialog" :aria-label="t('assistant.context.currentPage')"
        @keydown.esc="open = false">
        <div class="mb-1 flex border-b border-border px-2 py-1.5">
          <AssistantContextChip />
        </div>
        <label class="flex w-full cursor-pointer items-start gap-2 rounded-sm p-2 text-foreground hover:bg-accent has-[:focus-visible]:bg-accent">
          <AppIcon name="window" class="mt-0.5 shrink-0 text-muted-foreground" aria-hidden="true" />
          <span class="flex min-w-0 flex-1 flex-col gap-0.5">
            <span class="text-[13px] font-medium leading-5">{{ t('assistant.access.page.label') }}</span>
            <span class="text-xs leading-4 text-muted-foreground">{{ t('assistant.access.page.desc') }}</span>
          </span>
          <Switch class="mt-0.5" :model-value="assistant.pageAccess" :aria-label="t('assistant.access.page.label')"
            @update:model-value="(on: boolean) => assistant.setPageAccess(on)" />
        </label>
      </div>
    </PopoverContent>
  </Popover>
</template>

<script setup lang="ts">
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { PlusIcon } from '@lucide/vue'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAssistantStore } from '@/stores/assistant'
import AssistantContextChip from './AssistantContextChip.vue'

const { t } = useI18n()
const assistant = useAssistantStore()
const open = ref(false)
</script>
