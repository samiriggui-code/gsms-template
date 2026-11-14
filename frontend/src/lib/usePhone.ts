import { useMediaQuery } from '@vueuse/core'

/**
 * Téléphone (moins de 768 px) : les fenêtres et panneaux s'y ouvrent en « feuille » qui monte du bas,
 * comme dans l'app Claude. Même seuil que l'en-tête mobile de la plateforme.
 */
export const PHONE_MEDIA_QUERY = '(max-width: 767.98px)'

export function usePhone() {
  return useMediaQuery(PHONE_MEDIA_QUERY)
}

/** Classes communes d'une feuille du bas : pleine largeur, grands arrondis en haut, hauteur bornée. */
export const BOTTOM_SHEET_CLASS =
  'inset-x-0 top-auto bottom-0 left-0 right-0 h-auto max-h-[92dvh] !w-full !max-w-none translate-x-0 translate-y-0 rounded-t-[28px] rounded-b-none border-x-0 border-b-0 border-t pb-[env(safe-area-inset-bottom)]'
