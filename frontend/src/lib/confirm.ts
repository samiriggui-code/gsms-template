/**
 * Boîte de confirmation shadcn-vue (AlertDialog), à la place de DialogPlugin.confirm de TDesign.
 *
 *   if (await confirmDialog({ title, body, confirmText, destructive: true })) { … }
 *
 * Avec `onConfirm`, l'action s'exécute bouton en chargement et la boîte se ferme ensuite.
 * L'hôte <ConfirmHost /> est monté une fois dans App.vue.
 */
import { reactive } from 'vue'

export interface ConfirmOptions {
  title: string
  body?: string
  confirmText?: string
  cancelText?: string
  destructive?: boolean
  onConfirm?: () => unknown | Promise<unknown>
}

interface ConfirmState extends ConfirmOptions {
  open: boolean
  loading: boolean
  resolve?: (ok: boolean) => void
}

export const confirmState = reactive<ConfirmState>({ open: false, loading: false, title: '' })

export function confirmDialog(options: ConfirmOptions): Promise<boolean> {
  confirmState.resolve?.(false)
  return new Promise((resolve) => {
    Object.assign(confirmState, {
      body: undefined, confirmText: undefined, cancelText: undefined, destructive: false,
      onConfirm: undefined, ...options, open: true, loading: false, resolve,
    })
  })
}

export async function acceptConfirm() {
  if (confirmState.onConfirm) {
    confirmState.loading = true
    try {
      await confirmState.onConfirm()
    } finally {
      confirmState.loading = false
    }
  }
  settleConfirm(true)
}

export function settleConfirm(ok: boolean) {
  const resolve = confirmState.resolve
  confirmState.resolve = undefined
  confirmState.open = false
  resolve?.(ok)
}
