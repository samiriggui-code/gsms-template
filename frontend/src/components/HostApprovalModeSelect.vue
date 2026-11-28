<template>
  <DropdownMenu v-model:open="open">
    <GsTooltip :content="hint">
      <DropdownMenuTrigger as-child>
        <Button variant="outline" size="sm" type="button"
          class="host-approval-mode h-7 shrink-0 gap-1 rounded-md px-2.5 font-medium text-muted-foreground"
          :disabled="saving" :aria-label="label">
          <component :is="iconFor(mode)" class="size-3.5 shrink-0" aria-hidden="true" />
          <span class="whitespace-nowrap">{{ label }}</span>
          <ChevronDown class="size-3 opacity-60 transition-transform" :class="{ 'rotate-180': open }" aria-hidden="true" />
        </Button>
      </DropdownMenuTrigger>
    </GsTooltip>
    <DropdownMenuContent side="top" align="start" class="gs-ui w-auto min-w-40 rounded-lg p-1">
      <DropdownMenuRadioGroup :model-value="mode" @update:model-value="(m) => choose(m as HostApprovalMode)">
        <DropdownMenuRadioItem v-for="m in HOST_APPROVAL_MODES" :key="m" :value="m" :disabled="saving"
          class="min-h-8 justify-between gap-4 pl-2 pr-2 data-[state=checked]:font-medium data-[state=checked]:text-primary">
          <template #indicator-icon><span class="hidden" /></template>
          <span class="flex min-w-0 items-center gap-2">
            <component :is="iconFor(m)" class="size-3.5 shrink-0" aria-hidden="true" />
            <span>{{ $t(`input.hostApprovalMode.${m}`) }}</span>
          </span>
          <Check v-if="m === mode" class="size-3.5" aria-hidden="true" />
        </DropdownMenuRadioItem>
      </DropdownMenuRadioGroup>
    </DropdownMenuContent>
  </DropdownMenu>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Bot, Check, ChevronDown, UserCheck } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import GsTooltip from '@/components/gs/GsTooltip.vue'
import { getHostApprovalMode, setHostApprovalMode } from '@/api/chat/index'
import { HOST_APPROVAL_MODES, modeAfterLoad, parseHostApprovalMode, readModeResponse, type HostApprovalMode } from './hostApprovalMode'

const props = defineProps<{ sessionId: string }>()
const { t } = useI18n()
const mode = ref<HostApprovalMode>('ask')
const saving = ref(false)
const open = ref(false)
let generation = 0
const knownModes = new Map<string, HostApprovalMode>()

function iconFor(value: HostApprovalMode) {
  return value === 'auto' ? Bot : UserCheck
}

const label = computed(() => t(`input.hostApprovalMode.${mode.value}`))
const hint = computed(() => t(mode.value === 'auto' ? 'input.hostApprovalMode.autoHint' : 'input.hostApprovalMode.askHint'))

async function load(id: string) {
  if (!id) return
  const gen = ++generation
  mode.value = knownModes.get(id) ?? 'ask'
  let responseMode: HostApprovalMode | null = null
  try {
    responseMode = readModeResponse(await getHostApprovalMode(id)).mode
  } catch {
    responseMode = null
  }
  const next = modeAfterLoad(
    {
      sessionId: props.sessionId,
      generation,
      mode: mode.value,
      established: knownModes.has(props.sessionId),
    },
    { sessionId: id, generation: gen, mode: responseMode },
  )
  if (props.sessionId !== id || generation !== gen) return
  mode.value = next
  if (responseMode != null) knownModes.set(id, next)
}

async function choose(value: HostApprovalMode) {
  open.value = false
  const next = parseHostApprovalMode(value)
  if (next === mode.value) return
  const previous = mode.value
  const id = props.sessionId
  const gen = ++generation
  mode.value = next
  knownModes.set(id, next)
  saving.value = true
  try {
    const confirmed = readModeResponse(await setHostApprovalMode(id, next)).mode
    const applied = modeAfterLoad(
      {
        sessionId: props.sessionId,
        generation,
        mode: mode.value,
        established: knownModes.has(props.sessionId),
      },
      { sessionId: id, generation: gen, mode: confirmed },
    )
    if (props.sessionId !== id || generation !== gen) return
    mode.value = applied
    knownModes.set(id, applied)
  } catch {
    if (props.sessionId === id && generation === gen) {
      mode.value = previous
      knownModes.set(id, previous)
    }
    toast.error(t('input.hostApprovalMode.switchFailed'))
  } finally {
    saving.value = false
  }
}

watch(() => props.sessionId, (id) => { void load(id) }, { immediate: true })
</script>
