<script setup lang="ts">
// Vitrine qui défile seule une fois visible : chaque capture reste STEP_MS.
// Le focus clavier la met en pause ; un clic l'arrête pour de bon.
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowRight, ExternalLink } from '@lucide/vue'
import AppWindow from '@/components/site/AppWindow.vue'
import { iconFor } from '@/components/site/icons'
import type { GallerySlide } from '@/data/product'
import { cn } from '@/lib/utils'

const props = defineProps<{ id: string; label: string; slides: GallerySlide[] }>()

const STEP_MS = 4000
const AUTO_ROUNDS = 2
const root = ref<HTMLElement>()
const item = ref(0)
const shot = ref(0)
const auto = ref(true)
const steps = ref(0)
const visible = ref(false)
const paused = ref(false)
const totalSteps = computed(() => props.slides.reduce((n, s) => n + s.shots.length, 0))
const active = computed(() => props.slides[item.value])
const activeShot = computed(() => active.value.shots[shot.value])
const running = computed(() => auto.value && visible.value && !paused.value)

let observer: IntersectionObserver | undefined
let timer: number | undefined
onMounted(() => {
  observer = new IntersectionObserver(([entry]) => { visible.value = entry.isIntersecting }, { threshold: 0.4 })
  if (root.value) observer.observe(root.value)
})
onBeforeUnmount(() => { observer?.disconnect(); window.clearTimeout(timer) })

watch([running, item, shot], () => {
  window.clearTimeout(timer)
  if (!running.value || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  timer = window.setTimeout(() => {
    const lastView = shot.value + 1 >= props.slides[item.value].shots.length
    shot.value = lastView ? 0 : shot.value + 1
    if (lastView) item.value = (item.value + 1) % props.slides.length
    steps.value += 1
    if (steps.value >= totalSteps.value * AUTO_ROUNDS) auto.value = false
  }, STEP_MS)
})

function select(index: number, view = 0) {
  auto.value = false
  item.value = index
  shot.value = view
}
</script>

<template>
  <div :id="id" ref="root" class="grid items-start gap-6 lg:grid-cols-[minmax(0,380px)_minmax(0,1fr)]" @focusin="paused = true" @focusout="paused = false">
    <div class="flex flex-col gap-2" :aria-label="`Fonctionnalités ${label}`">
      <div v-for="(slide, index) in slides" :key="slide.name" :data-active="index === item"
        :class="cn('rounded-xl border p-4 transition-colors duration-150', index === item ? 'bg-card shadow-xs' : 'cursor-pointer border-transparent hover:bg-accent/50')"
        @click="index !== item && select(index)">
        <h3>
          <button type="button" :aria-pressed="index === item" class="flex w-full flex-col items-start gap-1 text-left" @click.stop="select(index)">
            <span :class="cn('flex items-center gap-2 text-sm font-medium', index === item ? 'text-primary' : 'text-muted-foreground')"><component :is="iconFor(slide.icon)" class="size-4" />{{ slide.name }}</span>
            <span class="text-base font-semibold text-foreground">{{ slide.title }}</span>
          </button>
        </h3>
        <div v-if="index === item" class="gs-page-in mt-2 flex flex-col gap-3">
          <p class="text-[15px] leading-relaxed text-muted-foreground">{{ slide.description }}</p>
          <div v-if="slide.shots.length > 1" class="flex flex-wrap gap-2" :aria-label="`Captures ${slide.name}`">
            <button v-for="(entry, view) in slide.shots" :key="entry.image" type="button" :aria-pressed="view === shot"
              :class="cn('inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-xs', view === shot ? 'bg-accent text-foreground' : 'border-transparent text-muted-foreground hover:bg-accent/50 hover:text-foreground')"
              @click.stop="select(index, view)">
              <component :is="iconFor(entry.icon ?? slide.icon)" class="size-3.5" />{{ entry.label }}
            </button>
          </div>
          <span v-if="auto" :key="`${item}-${shot}-${steps}-${running}`" aria-hidden="true" class="block h-0.5 overflow-hidden rounded-full bg-muted">
            <span class="block h-full origin-left bg-primary" :style="running ? { animation: `gallery-progress ${STEP_MS}ms linear forwards` } : { transform: 'scaleX(0)' }" />
          </span>
          <a v-if="slide.link" class="inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline" :href="slide.link">En savoir plus <ArrowRight class="size-4" /></a>
        </div>
      </div>
    </div>
    <AppWindow>
      <template #title>
          <component :is="iconFor(activeShot.icon ?? active.icon)" class="size-4 text-muted-foreground" />
          <span class="truncate">{{ active.name }}<em v-if="active.shots.length > 1 && activeShot.label" class="font-normal text-muted-foreground not-italic"> · {{ activeShot.label }}</em></span>
      </template>
      <template #actions>
        <a class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs transition-colors duration-150 hover:bg-accent hover:text-foreground" :href="`/docs/_home/product/${activeShot.image}.png`" target="_blank" rel="noreferrer"
          :aria-label="`Voir l’image originale de ${active.name} (nouvel onglet)`"><span class="max-sm:hidden">Image originale</span> <ExternalLink class="size-3.5" /></a>
      </template>
      <!-- Toutes les captures restent montées dans la même cellule : fondu sans changement de taille. -->
      <div class="grid">
        <template v-for="(slide, index) in slides" :key="slide.name">
          <div v-for="(entry, view) in slide.shots" :key="entry.image" :data-active="index === item && view === shot" :aria-hidden="!(index === item && view === shot)"
            :class="cn('col-start-1 row-start-1 transition-[opacity,transform] duration-[220ms] ease-[cubic-bezier(0.32,0.72,0,1)]', index === item && view === shot ? 'opacity-100' : 'pointer-events-none translate-y-1 opacity-0')">
            <img :src="`/docs/_home/product/${entry.image}.png`" :alt="entry.alt" width="3840" height="2112" loading="lazy" class="h-auto w-full" />
          </div>
        </template>
      </div>
    </AppWindow>
  </div>
</template>
