<template>
  <section class="flex flex-col gap-4" aria-labelledby="workspace-brand-title">
    <div class="flex flex-col gap-1">
      <h3 id="workspace-brand-title" class="text-base font-semibold text-foreground">{{ t('workspaceBrand.title') }}</h3>
      <p class="text-sm text-muted-foreground">{{ t('workspaceBrand.description') }}</p>
      <p v-if="!canEdit" class="text-sm text-muted-foreground">{{ t('workspaceBrand.adminOnly') }}</p>
    </div>

    <div class="grid gap-3 sm:grid-cols-2">
      <div v-for="slot in SLOTS" :key="slot" class="flex flex-col gap-3 rounded-lg border bg-card p-4 text-card-foreground">
        <div class="flex flex-col gap-0.5">
          <span class="text-sm font-medium">{{ t(`workspaceBrand.${slot}`) }}</span>
          <span class="text-xs text-muted-foreground">{{ t(`workspaceBrand.${slot}Hint`) }}</span>
        </div>

        <div
          class="flex h-20 items-center justify-center rounded-md border border-dashed bg-background p-3"
          :class="slot === 'icon' ? 'w-20' : 'w-full'"
        >
          <img v-if="brand[slot]" :src="brand[slot]" :alt="t(`workspaceBrand.${slot}`)" class="max-h-full max-w-full object-contain" />
          <BrandLogo v-else :mark="slot === 'icon'" alt="" :class="slot === 'icon' ? 'size-12' : 'h-8 w-auto'" />
        </div>
        <span v-if="!brand[slot]" class="text-xs text-muted-foreground">{{ t('workspaceBrand.default') }}</span>

        <div v-if="canEdit" class="flex flex-wrap gap-2">
          <Button variant="outline" size="sm" :disabled="saving" @click="pick(slot)">
            <ImageUp class="size-4" aria-hidden="true" />
            {{ brand[slot] ? t('workspaceBrand.replace') : t('workspaceBrand.choose') }}
          </Button>
          <Button v-if="brand[slot]" variant="ghost" size="sm" class="text-destructive" :disabled="saving" @click="save(slot, '')">
            <Trash2 class="size-4" aria-hidden="true" />
            {{ t('workspaceBrand.remove') }}
          </Button>
        </div>
      </div>
    </div>

    <input ref="fileInput" type="file" accept="image/png,image/jpeg,image/webp" class="hidden" @change="onFile" />
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { ImageUp, Trash2 } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import BrandLogo from '@/components/gs/BrandLogo.vue'
import { updateWorkspaceTheme } from '@/api/uiTheme'
import { useAuthStore } from '@/stores/auth'
import { DEFAULT_COLOR_THEME_ID } from '@/theme/presets'
import { setWorkspaceTheme, workspaceTheme } from '@/theme/useWorkspaceTheme'
import type { WorkspaceBrand } from '@/theme/types'

type Slot = 'logo' | 'icon'
const SLOTS: Slot[] = ['logo', 'icon']

const { t } = useI18n()
const authStore = useAuthStore()
const canEdit = computed(() => authStore.hasRole('admin'))
const saving = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)
let pendingSlot: Slot = 'logo'

const brand = computed<Required<WorkspaceBrand>>(() => ({
  logo: workspaceTheme.value?.brand?.logo ?? '',
  icon: workspaceTheme.value?.brand?.icon ?? '',
}))

function pick(slot: Slot) {
  pendingSlot = slot
  if (fileInput.value) {
    fileInput.value.value = ''
    fileInput.value.click()
  }
}

/**
 * Réduit l'image dans le navigateur avant l'envoi. Logo : au plus 160 px de haut et 640 de large,
 * proportions gardées. Icône : carré de 128 px, image entière centrée (rien n'est coupé).
 * Transparence gardée (WebP, sinon PNG).
 */
function resize(file: File, slot: Slot): Promise<string> {
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const img = new Image()
    img.onload = () => {
      const w = img.naturalWidth
      const h = img.naturalHeight
      const canvas = document.createElement('canvas')
      const ctx = canvas.getContext('2d')
      if (!ctx || !w || !h) {
        URL.revokeObjectURL(url)
        reject(new Error('image'))
        return
      }
      if (slot === 'icon') {
        const side = 128
        const scale = Math.min(side / w, side / h)
        canvas.width = side
        canvas.height = side
        ctx.drawImage(img, (side - w * scale) / 2, (side - h * scale) / 2, w * scale, h * scale)
      } else {
        const scale = Math.min(1, 160 / h, 640 / w)
        canvas.width = Math.max(1, Math.round(w * scale))
        canvas.height = Math.max(1, Math.round(h * scale))
        ctx.drawImage(img, 0, 0, canvas.width, canvas.height)
      }
      URL.revokeObjectURL(url)
      let data = canvas.toDataURL('image/webp', 0.9)
      if (!data.startsWith('data:image/webp')) data = canvas.toDataURL('image/png')
      resolve(data)
    }
    img.onerror = () => {
      URL.revokeObjectURL(url)
      reject(new Error('image'))
    }
    img.src = url
  })
}

async function onFile(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type)) {
    toast.error(t('workspaceBrand.badType'))
    return
  }
  try {
    await save(pendingSlot, await resize(file, pendingSlot))
  } catch {
    toast.error(t('workspaceBrand.badImage'))
  }
}

async function save(slot: Slot, value: string) {
  if (!canEdit.value || saving.value) return
  const current = workspaceTheme.value
  const next: WorkspaceBrand = { ...brand.value, [slot]: value }
  saving.value = true
  try {
    const res = await updateWorkspaceTheme({
      preset_id: current?.preset_id || DEFAULT_COLOR_THEME_ID,
      custom: current?.preset_id === 'custom' ? current.custom : undefined,
      brand: next,
    })
    if (!res?.success) throw new Error('refused')
    setWorkspaceTheme(res.data ?? { ...(current ?? { preset_id: DEFAULT_COLOR_THEME_ID }), brand: next })
    toast.success(t(value ? 'workspaceBrand.saved' : 'workspaceBrand.removed', { what: t(`workspaceBrand.${slot}`) }))
  } catch {
    toast.error(t('workspaceBrand.saveFailed'))
  } finally {
    saving.value = false
  }
}
</script>
