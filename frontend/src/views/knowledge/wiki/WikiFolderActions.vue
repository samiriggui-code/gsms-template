<template>
  <!-- Anchored in-place popup for folder actions. The trigger is icon-only to
       keep the directory row compact; everything (menu, name input, delete
       confirm) happens inside this one popup so no full-page dialog is spawned.
       click.stop on the trigger and content prevents the surrounding directory
       row from treating the interaction as an expand/collapse toggle. -->
  <Popover v-model:open="open" @update:open="onVisibleChange">
    <PopoverTrigger as-child>
      <span :class="['gs-ui', 'wiki-directory-action', 'wiki-directory-action--reveal', { 'is-open': open }]"
        role="button" tabindex="0" :aria-label="t('knowledgeEditor.wikiBrowser.folderActions')"
        :title="t('knowledgeEditor.wikiBrowser.folderActions')" @click.stop @dragstart.prevent.stop>
        <AppIcon name="more" />
      </span>
    </PopoverTrigger>
    <PopoverContent align="start" :class="contentClass" @click.stop>
      <div class="wiki-folder-menu">
        <div v-if="mode === 'menu'" class="popup-menu">
          <div class="popup-menu-item" @click="enterMode('create')">
            <AppIcon name="folder-add" class="menu-icon" />
            <span>{{ t('knowledgeEditor.wikiBrowser.newSubfolder') }}</span>
          </div>
          <div class="popup-menu-item" @click="emitRename">
            <AppIcon name="edit" class="menu-icon" />
            <span>{{ t('knowledgeEditor.wikiBrowser.renameFolder') }}</span>
          </div>
          <div class="popup-menu-item delete" @click="enterMode('delete')">
            <AppIcon name="delete" class="menu-icon" />
            <span>{{ t('knowledgeEditor.wikiBrowser.deleteFolder') }}</span>
          </div>
        </div>

        <div v-else-if="mode === 'create'" class="anchored-form-popup-inner">
          <div class="anchored-form-popup-title">{{ t('knowledgeEditor.wikiBrowser.newSubfolder') }}</div>
          <Input
            ref="inputRef"
            v-model="nameInput"
            :placeholder="t('knowledgeEditor.wikiBrowser.folderNamePlaceholder')"
            @keydown.enter.prevent="submitName"
          />
          <div class="anchored-form-popup-footer">
            <Button variant="outline" @click="open = false">
              {{ t('common.cancel') }}
            </Button>
            <Button :disabled="!nameInput.trim()" @click="submitName">
              {{ t('common.confirm') }}
            </Button>
          </div>
        </div>

        <div v-else class="anchored-form-popup-inner">
          <div class="anchored-form-popup-title">{{ t('knowledgeEditor.wikiBrowser.deleteFolder') }}</div>
          <div class="anchored-form-popup-body">
            {{
              deletable
                ? t('knowledgeEditor.wikiBrowser.deleteFolderConfirm', { name })
                : t('knowledgeEditor.wikiBrowser.deleteFolderNotEmpty')
            }}
          </div>
          <div class="anchored-form-popup-footer">
            <Button variant="outline" @click="open = false">
              {{ deletable ? t('common.cancel') : t('common.confirm') }}
            </Button>
            <Button v-if="deletable" variant="destructive" @click="submitDelete">
              {{ t('common.confirm') }}
            </Button>
          </div>
        </div>
      </div>
    </PopoverContent>
  </Popover>
</template>

<script setup lang="ts">
import { ref, computed, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from '@/components/gs/AppIcon.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

const props = withDefaults(defineProps<{
  name?: string
  pageCount?: number
  hasChildren?: boolean
}>(), {
  name: '',
  pageCount: 0,
  hasChildren: false,
})

const emit = defineEmits<{
  (e: 'create', name: string): void
  (e: 'rename'): void
  (e: 'delete'): void
}>()

const { t } = useI18n()

const open = ref(false)
const mode = ref<'menu' | 'create' | 'delete'>('menu')
const nameInput = ref('')
const inputRef = ref<{ $el?: HTMLInputElement } | null>(null)

const deletable = computed(() => props.pageCount === 0 && !props.hasChildren)

// Same look as the former popup: a compact menu, or a small anchored form.
const contentClass = computed(() => (
  mode.value === 'menu'
    ? 'wiki-folder-action-overlay w-auto min-w-[188px] p-1'
    : 'w-auto min-w-[300px] max-w-[min(392px,calc(100vw-24px))] px-4 py-3.5'
))

function onVisibleChange(visible: boolean) {
  if (!visible) {
    mode.value = 'menu'
    nameInput.value = ''
    return
  }
  mode.value = 'menu'
}

function enterMode(next: 'create' | 'delete') {
  mode.value = next
  if (next === 'create') {
    nameInput.value = ''
    nextTick(() => inputRef.value?.$el?.focus?.())
  }
}

function emitRename() {
  emit('rename')
  open.value = false
}

function submitName() {
  const value = nameInput.value.trim()
  if (!value) return
  emit('create', value)
  open.value = false
}

function submitDelete() {
  emit('delete')
  open.value = false
}
</script>

<style lang="less" scoped>
.wiki-directory-action {
  flex: 0 0 auto;
  display: inline-flex;
  align-items: center;
  font-size: var(--app-text-lg);
  color: var(--td-text-color-placeholder);
  cursor: pointer;
  transition: color var(--app-motion-fast), opacity var(--app-motion-fast);

  &:hover {
    color: var(--td-brand-color);
  }
}

.wiki-directory-action--reveal {
  opacity: 0;

  &.is-open {
    opacity: 1;
  }
}
</style>

<style lang="less">
// Menu chrome comes from card-more-popup + .popup-menu in dropdown-menu.less.
.wiki-folder-action-overlay {
  .wiki-folder-menu {
    min-width: 188px;
  }
}
</style>
