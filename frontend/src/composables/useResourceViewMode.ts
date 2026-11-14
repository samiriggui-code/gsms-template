import { ref, watch, type Ref } from 'vue'

export type ResourceViewMode = 'list' | 'grid'

/**
 * Choix Liste / Grille d'une page de ressources, mémorisé dans ce navigateur
 * (clé `gsknora.view.<page>`). Sans stockage disponible, le choix vaut pour la
 * visite en cours.
 */
export function useResourceViewMode(page: string, fallback: ResourceViewMode = 'grid'): Ref<ResourceViewMode> {
  const key = `gsknora.view.${page}`
  let initial = fallback
  try {
    const saved = localStorage.getItem(key)
    if (saved === 'list' || saved === 'grid') initial = saved
  } catch {
    // stockage indisponible
  }
  const mode = ref<ResourceViewMode>(initial)
  watch(mode, (value) => {
    try {
      localStorage.setItem(key, value)
    } catch {
      // stockage indisponible
    }
  })
  return mode
}
