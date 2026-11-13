<template>
  <div class="avatar-picker">
    <div class="image-input">
      <div class="image-input__wrapper">
        <img :src="current || BLANK_AVATAR" :alt="$t('common.avatar')" />
      </div>
      <t-tooltip :content="$t('avatarPicker.upload')" placement="top">
        <label class="image-input__action image-input__action--edit" :class="{ busy: saving }">
          <t-icon name="edit" />
          <input
            type="file"
            accept="image/png,image/jpeg,image/webp"
            :disabled="saving"
            @change="onFile"
          />
        </label>
      </t-tooltip>
      <t-tooltip v-if="current" :content="$t('avatarPicker.remove')" placement="top">
        <button
          type="button"
          class="image-input__action image-input__action--remove"
          :disabled="saving"
          @click="save('')"
        >
          <t-icon name="close" />
        </button>
      </t-tooltip>
    </div>
    <p class="hint">{{ $t('avatarPicker.hint') }}</p>

    <button type="button" class="gallery-toggle" @click="showGallery = !showGallery">
      <t-icon :name="showGallery ? 'chevron-up' : 'chevron-down'" />
      {{ $t('avatarPicker.gallery') }}
    </button>
    <div v-if="showGallery" class="avatar-grid">
      <button
        v-for="path in LIBRARY"
        :key="path"
        type="button"
        :class="['choice', { selected: path === current }]"
        :aria-label="$t('avatarPicker.choose')"
        :disabled="saving"
        @click="save(path)"
      >
        <img :src="path" alt="" loading="lazy" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'
import { useAuthStore } from '@/stores/auth'
import { updateMyAvatar } from '@/api/auth'

// Avatars from /public/media/avatars: the blank placeholder and the library.
const BLANK_AVATAR = '/media/avatars/blank.png'
const LIBRARY = Array.from({ length: 34 }, (_, i) => `/media/avatars/300-${i + 1}.png`)
// Uploaded photos are cropped to a square and resized before upload.
const AVATAR_SIZE = 256
const MAX_SOURCE_BYTES = 10 * 1024 * 1024

const { t } = useI18n()
const authStore = useAuthStore()
const saving = ref(false)
const showGallery = ref(false)

const current = computed(() => authStore.user?.avatar || '')

async function save(avatar: string) {
  if (avatar === current.value || saving.value) return
  saving.value = true
  const res = await updateMyAvatar(avatar)
  saving.value = false
  if (!res.success || !authStore.user) {
    MessagePlugin.error(res.message || t('avatarPicker.failed'))
    return
  }
  authStore.setUser({ ...authStore.user, avatar })
  MessagePlugin.success(t('avatarPicker.saved'))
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

async function onFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (!/^image\/(png|jpeg|webp)$/.test(file.type) || file.size > MAX_SOURCE_BYTES) {
    MessagePlugin.warning(t('avatarPicker.badFile'))
    return
  }
  try {
    await save(await resize(file))
  } catch {
    MessagePlugin.error(t('avatarPicker.badFile'))
  }
}
</script>

<style scoped lang="less">
.avatar-picker {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
}

.image-input {
  position: relative;
  width: 120px;
  height: 120px;
}

.image-input__wrapper {
  width: 120px;
  height: 120px;
  border-radius: var(--app-radius-lg, 12px);
  overflow: hidden;
  background: var(--td-bg-color-secondarycontainer);
  box-shadow: 0 6px 20px rgba(15, 23, 42, 0.12);
  border: 3px solid var(--td-bg-color-container);

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.image-input__action {
  position: absolute;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  cursor: pointer;
  background: var(--td-bg-color-container);
  color: var(--td-text-color-secondary);
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.18);
  transition: color 0.15s ease;

  &:hover {
    color: var(--td-brand-color);
  }

  input {
    display: none;
  }

  &.busy {
    opacity: 0.6;
    pointer-events: none;
  }
}

.image-input__action--edit {
  top: -10px;
  right: -10px;
}

.image-input__action--remove {
  bottom: -10px;
  right: -10px;
}

.hint {
  margin: 0;
  font-size: var(--app-text-sm);
  color: var(--td-text-color-placeholder);
}

.gallery-toggle {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 0;
  border: none;
  background: none;
  cursor: pointer;
  color: var(--td-brand-color);
  font-size: var(--app-text-sm);
}

.avatar-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(44px, 1fr));
  gap: 8px;
  width: 100%;
  max-width: 560px;
}

.choice {
  padding: 0;
  width: 44px;
  height: 44px;
  border-radius: 50%;
  overflow: hidden;
  border: 2px solid transparent;
  background: var(--td-bg-color-secondarycontainer);
  cursor: pointer;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  &.selected {
    border-color: var(--td-brand-color);
  }
}
</style>
