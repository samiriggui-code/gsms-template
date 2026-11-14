/**
 * Couleurs du thème en hexadécimal, pour les composants qui dessinent eux-mêmes
 * (orbe WebGL ElevenLabs, ondes sur canvas) et ne lisent pas les variables CSS.
 *
 * Chaque entrée est une expression CSS de jetons (ex. `var(--primary)` ou
 * `color-mix(in oklab, var(--primary) 50%, var(--background))`). Le navigateur la
 * calcule, puis un canvas 1×1 la ramène en #rrggbb, quel que soit l'espace de
 * couleur du thème (oklch, hsl…). Les valeurs suivent le changement de thème
 * (attributs de <html> ou feuille de style du sélecteur de thèmes).
 */
import { onBeforeUnmount, onMounted, ref, type Ref } from 'vue'

function toHex(cssColor: string, probe: HTMLElement, ctx: CanvasRenderingContext2D | null): string {
  probe.style.color = ''
  probe.style.color = cssColor
  const computed = getComputedStyle(probe).color
  if (!ctx) return computed
  ctx.clearRect(0, 0, 1, 1)
  ctx.fillStyle = '#000'
  ctx.fillStyle = computed
  ctx.fillRect(0, 0, 1, 1)
  const [r, g, b] = ctx.getImageData(0, 0, 1, 1).data
  return `#${[r, g, b].map((v) => v.toString(16).padStart(2, '0')).join('')}`
}

export function resolveThemeColors(expressions: string[]): string[] {
  if (typeof document === 'undefined') return expressions.map(() => '#000000')
  const probe = document.createElement('span')
  probe.style.display = 'none'
  // Dans .gs-ui pour hériter des jetons shadcn comme les écrans.
  probe.className = 'gs-ui'
  document.body.appendChild(probe)
  const canvas = document.createElement('canvas')
  canvas.width = 1
  canvas.height = 1
  const ctx = canvas.getContext('2d', { willReadFrequently: true })
  try {
    return expressions.map((expr) => toHex(expr, probe, ctx))
  } finally {
    probe.remove()
  }
}

export function useThemeColors<T extends string[]>(expressions: [...T]): Ref<string[]> {
  const colors = ref<string[]>(resolveThemeColors(expressions))
  let observer: MutationObserver | null = null
  const refresh = () => {
    const next = resolveThemeColors(expressions)
    if (next.join() !== colors.value.join()) colors.value = next
  }
  onMounted(() => {
    refresh()
    observer = new MutationObserver(refresh)
    observer.observe(document.documentElement, { attributes: true })
    observer.observe(document.head, { childList: true, subtree: true, characterData: true })
  })
  onBeforeUnmount(() => observer?.disconnect())
  return colors
}
