<template>
  <Popover v-if="running.length" v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        variant="ghost"
        size="sm"
        class="gs-ui h-7 shrink-0 gap-1.5 px-2.5 font-medium text-muted-foreground hover:text-foreground aria-expanded:bg-accent aria-expanded:text-foreground"
        :aria-expanded="open"
        :aria-label="$t('chat.backgroundWork.running', { count: running.length }, running.length)"
      >
        <span class="size-1.5 rounded-full bg-current" aria-hidden="true" />
        <span>{{ $t('chat.backgroundWork.running', { count: running.length }, running.length) }}</span>
      </Button>
    </PopoverTrigger>
    <PopoverContent side="top" align="start" class="gs-ui w-auto p-1.5">
      <div class="flex max-h-[280px] w-[min(320px,72vw)] flex-col gap-1 overflow-auto" role="list">
        <div v-for="item in running" :key="item.work_id" class="flex items-center gap-2" role="listitem">
          <Button
            variant="ghost"
            size="sm"
            class="h-auto min-w-0 flex-1 items-baseline justify-start gap-2 px-2 py-1.5 text-left font-normal"
            @click="openOutput(item.work_id)"
          >
            <span class="truncate">{{ item.title || item.work_id }}</span>
            <span v-if="elapsed(item)" class="shrink-0 text-muted-foreground tabular-nums">{{ elapsed(item) }}</span>
          </Button>
          <Button
            variant="ghost"
            size="sm"
            class="h-7 shrink-0 px-2 font-normal text-muted-foreground"
            :disabled="cancelling.has(item.work_id)"
            @click="onCancel(item.work_id)"
          >{{ $t('chat.backgroundWork.stop') }}</Button>
        </div>
      </div>
    </PopoverContent>
  </Popover>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { computed, onUnmounted, ref, watch } from 'vue'
import type { BackgroundWorkItem } from '@/api/chat/background-work'

const props = defineProps<{
  items: BackgroundWorkItem[]
  cancelWork: (workId: string) => Promise<void>
}>()
const emit = defineEmits<{ view: [workId: string] }>()
const cancelling = ref(new Set<string>())
const open = ref(false)
const now = ref(Date.now())
let clock: ReturnType<typeof setInterval> | undefined

const running = computed(() => props.items.filter((item) => item.state === 'running'))

function syncClock() {
  const live = running.value.some((item) => item.started_at)
  if (live && !clock) {
    clock = setInterval(() => { now.value = Date.now() }, 1000)
  } else if (!live && clock) {
    clearInterval(clock)
    clock = undefined
  }
}

watch(running, (items) => {
  syncClock()
  if (!items.length) open.value = false
  const ids = new Set(items.map((item) => item.work_id))
  const next = new Set([...cancelling.value].filter((id) => ids.has(id)))
  if (next.size !== cancelling.value.size) cancelling.value = next
}, { deep: true, immediate: true })

onUnmounted(() => {
  if (clock) clearInterval(clock)
})

function openOutput(workId: string) {
  open.value = false
  emit('view', workId)
}

async function onCancel(workId: string) {
  if (cancelling.value.has(workId)) return
  const next = new Set(cancelling.value)
  next.add(workId)
  cancelling.value = next
  try {
    await props.cancelWork(workId)
  } finally {
    // The request may fail while the job remains running. Always permit retry
    // after it settles; only an in-flight request should disable the button.
    const remaining = new Set(cancelling.value)
    remaining.delete(workId)
    cancelling.value = remaining
  }
}

function formatDuration(ms: number): string {
  const seconds = Math.max(0, Math.floor(ms / 1000))
  if (seconds < 60) return `${seconds}s`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes}m ${seconds % 60}s`
  const hours = Math.floor(minutes / 60)
  return `${hours}h ${minutes % 60}m`
}

function elapsed(item: BackgroundWorkItem): string {
  const start = Date.parse(item.started_at ?? '')
  if (!Number.isFinite(start)) return ''
  return formatDuration(now.value - start)
}
</script>
