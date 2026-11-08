/** Types des patrons de page (vues d'ensemble). Les valeurs viennent toujours de l'API, fournies par la page. */

export type Tone = 'danger' | 'warning' | 'success' | 'muted'

export interface KpiItem {
  key: string
  label: string
  value: string | number
  subtitle?: string
  icon: string
  /** Lien vers la liste filtrée. */
  to?: string
  tone?: Tone
  /**
   * Jauge sous le chiffre quand l'API donne une part et son tout :
   * les deux nombres viennent de l'API, la jauge ne fait que les dessiner.
   */
  meter?: { value: number; max: number }
}
