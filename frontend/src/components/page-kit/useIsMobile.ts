/** Vrai sous 768 px (téléphone) : la liste passe en cartes et les barres se replient. */
import { ref, type Ref } from 'vue'

const MOBILE_QUERY = '(max-width: 767px)'
const isMobile = ref(typeof window !== 'undefined' && !!window.matchMedia?.(MOBILE_QUERY).matches)

if (typeof window !== 'undefined' && window.matchMedia) {
  window.matchMedia(MOBILE_QUERY).addEventListener?.('change', (e) => { isMobile.value = e.matches })
}

export function useIsMobile(): Ref<boolean> {
  return isMobile
}
