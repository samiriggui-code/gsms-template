<template>
  <DropdownMenu v-model:open="open">
    <DropdownMenuTrigger as-child>
      <Button variant="ghost" size="sm"
        class="h-7 shrink-0 gap-1 rounded-sm px-2 text-[13px] text-muted-foreground has-[>svg]:px-2"
        :class="{ 'text-warning hover:text-warning': assistant.effectiveAccessLevel === 'auto_write' }"
        :aria-label="`${t('assistant.access.title')}: ${t(`assistant.access.levels.${assistant.effectiveAccessLevel}.label`)}`">
        <AppIcon :name="LEVEL_ICONS[assistant.effectiveAccessLevel]" />
        <span class="whitespace-nowrap">
          {{ t(`assistant.access.levels.${assistant.effectiveAccessLevel}.label`) }}
        </span>
        <ChevronDownIcon class="size-3 text-muted-foreground transition-transform" :class="{ 'rotate-180': open }" aria-hidden="true" />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent side="top" align="start" class="gs-ui w-[260px] p-2">
      <DropdownMenuLabel class="mb-0.5 border-b border-border text-[13px] text-muted-foreground">
        {{ t('assistant.access.title') }}
      </DropdownMenuLabel>
      <DropdownMenuRadioGroup :model-value="assistant.effectiveAccessLevel"
        @update:model-value="(level) => pick(level as AssistantAccessLevel)">
        <DropdownMenuRadioItem v-for="level in ASSISTANT_ACCESS_LEVELS" :key="level" :value="level"
          :disabled="!allowed(level)" class="items-start gap-2 data-[state=checked]:bg-muted">
          <template #indicator-icon>
            <CheckIcon class="size-3.5 text-primary" />
          </template>
          <AppIcon :name="LEVEL_ICONS[level]" class="mt-0.5 shrink-0 text-muted-foreground" />
          <span class="flex min-w-0 flex-1 flex-col gap-0.5">
            <span class="text-[13px] font-medium leading-5">{{ t(`assistant.access.levels.${level}.label`) }}</span>
            <span class="text-xs leading-4 text-muted-foreground">
              {{ allowed(level) ? t(`assistant.access.levels.${level}.desc`) : t('assistant.access.capped') }}
            </span>
          </span>
        </DropdownMenuRadioItem>
      </DropdownMenuRadioGroup>
    </DropdownMenuContent>
  </DropdownMenu>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { CheckIcon, ChevronDownIcon } from '@lucide/vue'
import AppIcon from '@/components/gs/AppIcon.vue'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAssistantStore } from '@/stores/assistant'
import {
  ASSISTANT_ACCESS_LEVELS,
  capAssistantAccessLevel,
  type AssistantAccessLevel,
} from '@/api/assistant'

const LEVEL_ICONS: Record<AssistantAccessLevel, string> = {
  read_only: 'browse',
  confirm: 'secured',
  auto_write: 'edit',
}

const { t } = useI18n()
const assistant = useAssistantStore()
const open = ref(false)

const allowed = (level: AssistantAccessLevel) => capAssistantAccessLevel(level, assistant.accessCeiling) === level

function pick(level: AssistantAccessLevel) {
  if (!allowed(level)) return
  assistant.setAccessLevel(level)
  open.value = false
}
</script>
