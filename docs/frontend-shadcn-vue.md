# Front : shadcn-vue remplace TDesign

Décision de samir du 13 nov. 2026, après la comparaison VeanUI / shadcn-vue (maquettes de la landing, de la connexion et du back office, en desktop et en mobile 390 px).

## La règle

1. **Tout nouvel écran ou composant d'interface utilise shadcn-vue** (`frontend/src/components/ui/`) et Tailwind v4. Plus aucun nouveau `<t-…>` TDesign.
2. **TDesign (Tencent) est retiré écran par écran.** Quand on touche un écran, on le migre. Une fois le dernier écran migré, on supprime `tdesign-vue-next`, `tdesign-icons-vue-next`, `tdesign.css` et `tdesign-overrides.less` (accord de samir donné le 13 nov. 2026).
3. **Icônes : Lucide** (`@lucide/vue`), à la place de `t-icon`.
4. **Couleurs : jetons uniquement** (`bg-primary`, `text-muted-foreground`, `border-border`, `text-destructive`…). Pas de couleur en dur. Les jetons shadcn sont branchés sur les jetons TDesign dans `frontend/src/assets/theme/shadcn.css` : même bleu `#0051ff`, et le mode sombre suit l'attribut `theme-mode`. Quand TDesign partira, on remplacera ces renvois par des valeurs directes, au même endroit.
5. **Statuts** : `Badge` a trois variantes ajoutées pour GsKnora, `success`, `warning` et `info`, en plus de `default`, `secondary`, `destructive` et `outline`.
6. **Mobile d'abord** : chaque écran migré est vérifié à 390 px (iPhone Safari de samir), en police Petite, Normale et Grande.
7. **Textes** : toujours par `vue-i18n` (français d'abord, anglais ensuite). shadcn-vue n'embarque aucun texte.

## Comment c'est installé

- **Composants** : toute la bibliothèque du registre `new-york-v4` de shadcn-vue est copiée dans `frontend/src/components/ui/`. Ils viennent du clone `research/shadcn-vue` (commit `d1bf1b3`, licence MIT). Le code nous appartient : on peut le modifier. Imports : `@/components/ui/<nom>` et `@/lib/utils` (`cn`).
- **Ajouter ou mettre à jour un composant** : `npx shadcn-vue@latest add <nom>` depuis `frontend/` (voir `components.json`), ou recopier depuis `research/shadcn-vue/apps/v4/registry/new-york-v4/ui/`.
- **Classe `gs-ui`** : la racine de chaque écran migré porte `class="gs-ui"`. Elle active la remise à zéro du navigateur (l'équivalent du preflight) pour cet écran seulement : liens, boutons, titres, listes, images.
- **Tailwind v4** sans « preflight » (la remise à zéro globale casserait TDesign) et dans des `@layer`, donc les styles TDesign ou Less existants restent prioritaires. Les utilitaires ne sont générés que pour les fichiers de `src/components/ui/`, `src/components/gs/` et `src/views/gs/` (directives `@source` dans `shadcn.css`). **Un nouveau dossier d'écrans migrés doit être ajouté là**, sinon ses classes Tailwind ne sortent pas.
- **`lightningcss`** : l'override hérité de WeKnora le désactivait (`"none"`). Tailwind v4 en a besoin, il est donc fixé à `1.33.0`.
- Quatre classes d'écrans existants portaient un nom d'utilitaire Tailwind et ont été renommées : `.table` → `.pk-list-table` (PkListPage), `.block` → `.cost-alert` et `.review-block` (Pilotage), `.filter` → `.rating-filter`, `.grid` → `.avatar-grid` (AvatarPicker).

## Ordre de migration

| Lot | Contenu |
| --- | --- |
| 1 | Socle : bibliothèque, Tailwind, jetons, règle (ce document) |
| 2 | Connexion, inscription et choix de l'espace (`views/auth/`), notifications `vue-sonner` (`toast`) à la place de `MessagePlugin` |
| 3 | Coque du back office : barre latérale, en-tête, tiroir mobile (`views/platform/`) |
| 4 | Pilotage (coûts, évaluations, garde-fous) |
| 5 | Bases de connaissances et documents |
| 6 | Agents, automatisations, intégrations |
| 7 | Paramètres et administration |
| 8 | Chat (le plus gros morceau) et bulle intégrée (`embed`) |
| 9 | Retrait de TDesign |

La landing publique est dans `website-docs/homepage/` (Next.js, React) : elle n'utilise pas TDesign. Pour la moderniser, la version React de shadcn (shadcn/ui) est l'équivalent direct.
