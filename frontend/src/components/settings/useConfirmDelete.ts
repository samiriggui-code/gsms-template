import { confirmDialog } from '@/lib/confirm'
import { useI18n } from 'vue-i18n'

interface ConfirmDeleteOptions {
  title?: string
  body: string
  confirmText?: string
  cancelText?: string
  onConfirm: () => Promise<void> | void
}

/**
 * Confirmation unique avant une suppression : boîte de confirmation commune (confirmDialog, shadcn-vue), bouton
 * rouge. L'action s'exécute bouton en chargement, puis la boîte se ferme (comme avec l'ancien DialogPlugin).
 * Renvoie une promesse : true si l'utilisateur a confirmé.
 */
export function useConfirmDelete() {
  const { t } = useI18n()

  return (opts: ConfirmDeleteOptions) => confirmDialog({
    title: opts.title || (t('common.confirmDelete') as string),
    body: opts.body,
    confirmText: opts.confirmText || (t('common.delete') as string),
    cancelText: opts.cancelText || (t('common.cancel') as string),
    destructive: true,
    onConfirm: opts.onConfirm,
  })
}
