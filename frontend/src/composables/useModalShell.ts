import { onBeforeUnmount, onMounted } from 'vue'
import { confirmDialog } from '@/lib/confirm'
import { useI18n } from 'vue-i18n'
import { registerUnsavedChanges } from '@/utils/unsavedChanges'

/**
 * 全屏"设置类"弹窗（Settings / AgentEditor / OrganizationSettings / KnowledgeBaseEditor）
 * 共用的壳层交互：
 *   - Esc 关闭（当有 TDesign 弹窗 / 抽屉 / 弹层叠在上面时不响应，让它们先关）
 *   - 遮罩点击关闭
 *   - 有未保存更改时先弹二次确认
 *
 * 用法：
 *   const shell = useModalShell({
 *     visible: () => props.visible,
 *     close: () => emit('update:visible', false),
 *     snapshot: () => formData.value,   // 可选：参与 dirty 比较的数据
 *   })
 *   // 数据加载完成 / 保存成功后：shell.markClean()
 *   // 模板：@click.self="shell.requestClose"，关闭按钮 @click="shell.requestClose"
 */
export interface ModalShellOptions {
  visible: () => boolean
  close: () => void
  /** 参与 dirty 比较的数据；不传则不做未保存提示 */
  snapshot?: () => unknown
  /** 加载期间表单不可编辑，初始化赋值不算未保存修改 */
  loading?: () => boolean
  /** 返回 true 时跳过 Esc（例如组件内部自绘的弹层正打开） */
  ignoreEscape?: () => boolean
}

function serialize(value: unknown): string {
  try {
    return JSON.stringify(value ?? null)
  } catch {
    return ''
  }
}

/**
 * Une fenêtre, un tiroir ou un menu est-il ouvert par-dessus (TDesign, ou shadcn-vue / reka-ui depuis la migration) ?
 * Échap le ferme d'abord, pas la fenêtre de réglages.
 */
const SHADCN_OPEN_LAYER = [
  'dialog-content', 'alert-dialog-content', 'sheet-content', 'popover-content', 'select-content',
  'dropdown-menu-content', 'dropdown-menu-sub-content', 'combobox-list', 'hover-card-content', 'context-menu-content',
].map((slot) => `[data-slot="${slot}"][data-state="open"]`).join(', ')

function hasOpenTDesignOverlay(): boolean {
  if (typeof document === 'undefined') return false
  if (document.querySelector(SHADCN_OPEN_LAYER)) return true
  const dialogCtx = document.querySelector<HTMLElement>('.t-dialog__ctx')
  if (dialogCtx && dialogCtx.style.display !== 'none') return true
  if (document.querySelector('.t-drawer--open')) return true
  const popups = document.querySelectorAll<HTMLElement>('.t-popup')
  for (const popup of popups) {
    if (popup.style.display !== 'none') return true
  }
  return false
}

export function useModalShell(options: ModalShellOptions) {
  const { t } = useI18n()
  let cleanSnapshot = serialize(options.snapshot?.())
  let confirming = false

  const markClean = () => {
    cleanSnapshot = serialize(options.snapshot?.())
  }

  const isDirty = () => {
    if (!options.snapshot || options.loading?.()) return false
    return serialize(options.snapshot()) !== cleanSnapshot
  }

  // Template handlers pass the DOM event as the first argument, so only call
  // afterClose when it really is a callback.
  const requestClose = (afterClose?: unknown) => {
    if (!options.visible() || confirming) return
    const close = () => {
      options.close()
      if (typeof afterClose === 'function') afterClose()
    }
    if (!isDirty()) {
      close()
      return
    }
    confirming = true
    void confirmDialog({
      title: t('common.unsavedChanges.title'),
      body: t('common.unsavedChanges.body'),
      confirmText: t('common.unsavedChanges.discard'),
      cancelText: t('common.unsavedChanges.keepEditing'),
      destructive: true,
    }).then((ok) => {
      confirming = false
      if (ok) close()
    })
  }

  const onKeydown = (event: KeyboardEvent) => {
    if (event.key !== 'Escape' || !options.visible()) return
    if (options.ignoreEscape?.()) return
    if (hasOpenTDesignOverlay()) return
    requestClose()
  }

  let unregister: (() => void) | null = null
  onMounted(() => {
    window.addEventListener('keydown', onKeydown)
    unregister = registerUnsavedChanges(() => options.visible() && isDirty())
  })
  onBeforeUnmount(() => {
    window.removeEventListener('keydown', onKeydown)
    unregister?.()
  })

  return { requestClose, markClean, isDirty }
}
