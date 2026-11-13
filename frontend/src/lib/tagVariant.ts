/** Thème de t-tag TDesign → variante de Badge shadcn (success, warning et info ajoutées pour GsKnora). */
export type BadgeVariant = 'default' | 'secondary' | 'destructive' | 'outline' | 'success' | 'warning' | 'info'

export function tagVariant(theme?: string | null): BadgeVariant {
  switch (theme) {
    case 'primary': return 'info'
    case 'success': return 'success'
    case 'warning': return 'warning'
    case 'danger':
    case 'error': return 'destructive'
    default: return 'secondary'
  }
}
