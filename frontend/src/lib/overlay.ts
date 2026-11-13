/**
 * Cohabitation shadcn-vue / TDesign : un clic dans un menu TDesign (téléporté dans <body>)
 * ne doit pas fermer un dialogue ou un popover shadcn ouvert au-dessus.
 * Usage : <DialogContent @interact-outside="keepTdesignOverlays">.
 * À retirer avec TDesign (lot 9).
 */
export function keepTdesignOverlays(event: Event) {
  const original = (event as CustomEvent<{ originalEvent?: Event }>).detail?.originalEvent
  const target = (original?.target ?? null) as Element | null
  if (target?.closest?.('.t-popup, .t-dialog__ctx, .t-drawer, .t-message, .t-image-viewer')) {
    event.preventDefault()
  }
}
