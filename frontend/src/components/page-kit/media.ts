/** Adresses de la médiathèque (`frontend/public/media`), servie sous `${BASE_URL}media/…`. */

/** Adresse publique d'un fichier de la médiathèque (`file-types/pdf.svg` → `/media/file-types/pdf.svg`). */
export function mediaUrl(path: string): string {
  return `${import.meta.env.BASE_URL}media/${path.replace(/^\/+/, '')}`
}

/** Illustration et sa variante pour le thème sombre (`N.svg` / `N-dark.svg`). */
export function illustration(n: number): { light: string; dark: string } {
  return { light: mediaUrl(`illustrations/${n}.svg`), dark: mediaUrl(`illustrations/${n}-dark.svg`) }
}

/**
 * Adresse d'une image enregistrée en base (chemin relatif à la médiathèque), jamais une adresse externe.
 * Sans chemin, `null` (la page garde les initiales ou son icône).
 */
export function mediaSrc(path?: string | null): string | null {
  const p = (path ?? '').trim().replace(/^\/+/, '')
  if (!p || p.includes('..') || /^[a-z][a-z0-9+.-]*:/i.test(p)) return null
  return `${import.meta.env.BASE_URL}${p}`
}
