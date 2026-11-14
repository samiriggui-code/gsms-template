/**
 * Pages métier de l'application bâtie sur GsKnora (Qualiopi, plateforme…), affichées EN HAUT de la
 * barre latérale. Les pages du moteur GsKnora (conversation, bases, agents…) sont, elles, en bas,
 * juste au-dessus du menu utilisateur.
 *
 * Vide dans GsKnora seul : chaque application de la famille GSMS remplit cette liste dans son dépôt.
 *
 * Exemple :
 *   { key: 'dossiers', title: 'Dossiers', to: '/platform/dossiers', icon: 'folder' }
 */
export type AppMenuItem = {
  /** Identifiant stable (sert aussi au repère data-guide="nav-app-<key>"). */
  key: string
  /** Libellé affiché, ou clé de traduction (ex. 'appMenu.dossiers'). */
  title: string
  /** Route de la page. */
  to: string
  /** Nom d'icône compris par components/gs/AppIcon.vue (Lucide). */
  icon?: string
}

export const APP_MENU_ITEMS: AppMenuItem[] = []
