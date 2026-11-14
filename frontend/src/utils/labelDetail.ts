/**
 * Ponctuation « libellé : détail » selon la langue de l'interface.
 *
 * L'interface n'existe qu'en français (principal) et en anglais :
 * - français : « Libellé : « détail » » — espace insécable avant le deux-points
 *   et à l'intérieur des guillemets ;
 * - anglais : « Label: “detail” ».
 *
 * Ce module ne dépend pas de l'instance vue-i18n (pas de cycle d'import, et
 * utilisable dans les tests Node) : la langue est passée explicitement, ou
 * déduite d'une fonction de traduction (clé `common.colonSeparator`), ou lue
 * dans `<html lang>` (synchronisé par i18n/resolveDefaultLocale.ts), avec
 * repli sur le français.
 */

export type UiLanguage = 'fr' | 'en'

/** Espace insécable (U+00A0). */
export const NBSP = ' '

type TranslateLike = (key: string) => unknown

/** Normalise une locale (« fr-FR », « en », « en-US »…) ; défaut : français. */
export function resolveUiLanguage(locale?: string | null): UiLanguage {
  let tag = typeof locale === 'string' ? locale.trim() : ''
  if (!tag && typeof document !== 'undefined') {
    tag = document.documentElement?.lang || ''
  }
  return tag.toLowerCase().startsWith('en') ? 'en' : 'fr'
}

/**
 * Langue d'après une fonction de traduction : `common.colonSeparator` vaut
 * « : » précédé d'une espace en français et « : » sans espace en anglais.
 * Si la clé n'est pas traduite (fonction factice), on retombe sur `<html lang>`.
 */
export function uiLanguageFromTranslation(t?: TranslateLike | null): UiLanguage {
  if (typeof t === 'function') {
    try {
      const sep = t('common.colonSeparator')
      if (typeof sep === 'string') {
        if (sep.startsWith(':')) return 'en'
        if (/^\s+:/.test(sep)) return 'fr'
      }
    } catch {
      // traduction indisponible : repli ci-dessous
    }
  }
  return resolveUiLanguage()
}

function languageOf(lang?: UiLanguage | string | null): UiLanguage {
  return lang === 'en' || lang === 'fr' ? lang : resolveUiLanguage(lang)
}

/** Séparateur entre un libellé et sa valeur : «  : » en français, « : » en anglais. */
export function colonSeparator(lang?: UiLanguage | string | null): string {
  return languageOf(lang) === 'en' ? ': ' : `${NBSP}: `
}

/** Met un texte entre guillemets : « … » en français, “…” en anglais. */
export function quoteText(text: string, lang?: UiLanguage | string | null): string {
  return languageOf(lang) === 'en' ? `“${text}”` : `«${NBSP}${text}${NBSP}»`
}

/** « Libellé : valeur » (sans guillemets) ; renvoie le libellé seul si la valeur est vide. */
export function labelValue(label: string, value: string, lang?: UiLanguage | string | null): string {
  if (!value) return label
  return `${label}${colonSeparator(lang)}${value}`
}

/** « Libellé : « détail » » ; renvoie le libellé seul si le détail est vide. */
export function labelDetail(label: string, detail: string, lang?: UiLanguage | string | null): string {
  if (!detail) return label
  const language = languageOf(lang)
  return `${label}${colonSeparator(language)}${quoteText(detail, language)}`
}
