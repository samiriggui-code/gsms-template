/**
 * Règles de pluriel personnalisées pour vue-i18n.
 *
 * L'interface n'existe qu'en français (fr-FR) et en anglais (en-US) : la règle
 * intégrée de vue-i18n (« one » / « other ») suffit pour ces deux langues, donc
 * aucune règle spécifique n'est déclarée ici. Le point d'entrée est conservé
 * pour pouvoir en ajouter une si une langue d'interface l'exige un jour.
 */
export const pluralRules: Record<string, (choice: number, choicesLength: number) => number> = {}
