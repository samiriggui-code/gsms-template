<template>
  <div class="gs-ui flex min-w-0 flex-col gap-4 sm:flex-row sm:items-center">
    <!-- Current photo, or the initials when there is none. -->
    <Avatar v-if="!hideAvatar" class="size-24 shrink-0 rounded-full border bg-muted text-2xl shadow-sm">
      <AvatarImage v-if="current" :src="current" :alt="$t('common.avatar')" class="object-cover" />
      <AvatarFallback class="bg-muted text-2xl font-semibold text-muted-foreground">{{ initials }}</AvatarFallback>
    </Avatar>

    <div class="flex min-w-0 flex-1 flex-col gap-3">
      <!-- Drop zone: click or drag an image; on a phone it opens the photo library or the camera. -->
      <label
        :class="cn(
          'flex min-h-20 cursor-pointer flex-col items-center justify-center gap-1 rounded-lg border border-dashed px-4 py-3 text-center text-sm text-muted-foreground transition-colors hover:border-primary hover:bg-primary/5',
          dragging && 'border-primary bg-primary/5',
          saving && 'pointer-events-none opacity-60',
        )"
        @dragover.prevent="dragging = true"
        @dragleave.prevent="dragging = false"
        @drop.prevent="onDrop"
      >
        <ImageUpIcon class="size-5 text-primary" />
        <span class="font-medium text-foreground">{{ $t('userProfile.page.photo.drop') }}</span>
        <span class="text-xs">{{ $t('avatarPicker.hint') }}</span>
        <input type="file" accept="image/png,image/jpeg,image/webp" class="sr-only" :disabled="saving" @change="onFile" />
      </label>

      <div class="flex flex-wrap gap-2">
        <Button variant="outline" size="sm" :disabled="saving" @click="galleryOpen = true">
          <LayoutGridIcon />{{ $t('userProfile.page.photo.gallery') }}
        </Button>
        <Button v-if="current" variant="ghost" size="sm" class="text-destructive hover:text-destructive" :disabled="saving" @click="save('')">
          <Trash2Icon />{{ $t('userProfile.page.photo.remove') }}
        </Button>
        <Spinner v-if="saving" class="self-center" />
      </div>
    </div>

    <Dialog v-model:open="galleryOpen">
      <DialogContent class="gs-ui sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{{ $t('userProfile.page.photo.galleryTitle') }}</DialogTitle>
          <DialogDescription>{{ $t('userProfile.page.photo.galleryDesc') }}</DialogDescription>
        </DialogHeader>
        <div class="grid max-h-[60vh] grid-cols-5 gap-3 overflow-y-auto p-1 sm:grid-cols-6">
          <Button type="button"
            v-for="path in LIBRARY"
            :key="path"
            variant="ghost"
            :class="cn(
              'aspect-square size-auto overflow-hidden rounded-full border-2 border-transparent bg-muted p-0 transition hover:scale-105 hover:bg-muted',
              path === current && 'border-primary ring-2 ring-primary/30',
            )"
            :aria-label="$t('avatarPicker.choose')"
            :aria-pressed="path === current"
            :disabled="saving"
            @click="pick(path)"
          >
            <img :src="path" alt="" loading="lazy" class="size-full object-cover" />
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { toast } from 'vue-sonner'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ImageUpIcon, LayoutGridIcon, Trash2Icon } from '@lucide/vue'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'
import { cn } from '@/lib/utils'
import { useAuthStore } from '@/stores/auth'
import { updateMyAvatar } from '@/api/auth'

// hideAvatar: the page already shows the photo next to the user's name.
const props = defineProps<{ name?: string; hideAvatar?: boolean }>()

// Avatar library in /public/media/avatars.
const LIBRARY = Array.from({ length: 34 }, (_, i) => `/media/avatars/300-${i + 1}.png`)
// Uploaded photos are cropped to a square and resized before upload.
const AVATAR_SIZE = 256
const MAX_SOURCE_BYTES = 10 * 1024 * 1024

const { t } = useI18n()
const authStore = useAuthStore()
const saving = ref(false)
const dragging = ref(false)
const galleryOpen = ref(false)

const current = computed(() => authStore.user?.avatar || '')

const initials = computed(() => {
  const source = (props.name || authStore.user?.username || authStore.user?.email || '?').trim()
  const words = source.split(/[\s@._-]+/).filter(Boolean)
  return ((words[0]?.[0] || '?') + (words[1]?.[0] || '')).toUpperCase()
})

async function save(avatar: string) {
  if (avatar === current.value || saving.value) return
  saving.value = true
  const res = await updateMyAvatar(avatar)
  saving.value = false
  if (!res.success || !authStore.user) {
    toast.error(res.message || t('avatarPicker.failed'))
    return
  }
  authStore.setUser({ ...authStore.user, avatar })
  toast.success(t('avatarPicker.saved'))
}

async function pick(path: string) {
  galleryOpen.value = false
  await save(path)
}

/** Center-crops the image to a square and encodes it as a small WebP (JPEG fallback). */
function resize(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const img = new Image()
    img.onload = () => {
      const side = Math.min(img.naturalWidth, img.naturalHeight)
      const canvas = document.createElement('canvas')
      canvas.width = AVATAR_SIZE
      canvas.height = AVATAR_SIZE
      const ctx = canvas.getContext('2d')
      if (!ctx) {
        URL.revokeObjectURL(url)
        reject(new Error('canvas'))
        return
      }
      ctx.drawImage(
        img,
        (img.naturalWidth - side) / 2,
        (img.naturalHeight - side) / 2,
        side,
        side,
        0,
        0,
        AVATAR_SIZE,
        AVATAR_SIZE,
      )
      URL.revokeObjectURL(url)
      let data = canvas.toDataURL('image/webp', 0.85)
      if (!data.startsWith('data:image/webp')) data = canvas.toDataURL('image/jpeg', 0.85)
      resolve(data)
    }
    img.onerror = () => {
      URL.revokeObjectURL(url)
      reject(new Error('decode'))
    }
    img.src = url
  })
}

async function upload(file: File | undefined) {
  if (!file) return
  if (!/^image\/(png|jpeg|webp)$/.test(file.type) || file.size > MAX_SOURCE_BYTES) {
    toast.warning(t('avatarPicker.badFile'))
    return
  }
  try {
    await save(await resize(file))
  } catch {
    toast.error(t('avatarPicker.badFile'))
  }
}

function onFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  void upload(file)
}

function onDrop(event: DragEvent) {
  dragging.value = false
  void upload(event.dataTransfer?.files?.[0])
}
</script>
