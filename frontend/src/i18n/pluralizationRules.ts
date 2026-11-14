/**
 * Règles de pluriel personnalisées pour vue-i18n.
 *
 * L'interface n'existe qu'en français (fr-FR) et en anglais (en-US).
 *
 * - en-US garde la règle intégrée de vue-i18n : « 1 » au singulier, tout le
 *   reste (y compris 0) au pluriel.
 * - fr-FR : en français, 0 et 1 prennent le singulier (« 0 dossier »,
 *   « 1 document »), 2 et plus le pluriel. La règle intégrée mettait 0 au
 *   pluriel (« 0 dossiers »).
 *
 * vue-i18n choisit la forme d'après le nombre passé en troisième argument
 * (`t(key, { … }, n)`), en deuxième (`t(key, n)`), ou implicitement d'après le
 * paramètre nommé `count` (ou `n`) s'il s'agit d'un nombre.
 */
export type PluralRule = (choice: number, choicesLength: number) => number

/**
 * Règle française.
 * - 2 formes « singulier | pluriel » : 0 et 1 → singulier, 2+ → pluriel.
 * - 3 formes « zéro | singulier | pluriel » : 0 → zéro, 1 → singulier, 2+ → pluriel.
 */
export const frenchPluralRule: PluralRule = (choice, choicesLength) => {
  const n = Math.abs(choice)
  if (choicesLength === 2) return n < 2 ? 0 : 1
  return Math.min(n, 2)
}

export const pluralRules: Record<string, PluralRule> = {
  'fr-FR': frenchPluralRule,
}
