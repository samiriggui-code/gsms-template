# Front : shadcn-vue remplace TDesign

Décision de samir du 13 nov. 2026, après la comparaison VeanUI / shadcn-vue (maquettes de la landing, de la connexion et du back office, en desktop et en mobile 390 px).

## La règle

1. **Tout nouvel écran ou composant d'interface utilise shadcn-vue** (`frontend/src/components/ui/`) et Tailwind v4. Plus aucun nouveau `<t-…>` TDesign.
2. **TDesign (Tencent) est retiré** (lot 9, 14 nov. 2026) : plus de `tdesign-vue-next`, `tdesign-icons-vue-next`, `tdesign.css` ni `tdesign-overrides.less`. Les variables `--td-*` restent : elles sont définies par notre `theme.css` (clair et sombre) et servent de jetons à tout le code Less.
3. **Icônes : Lucide** (`@lucide/vue`), à la place de `t-icon`.
4. **Couleurs : jetons uniquement** (`bg-primary`, `text-muted-foreground`, `border-border`, `text-destructive`…). Pas de couleur en dur. Les jetons shadcn sont branchés sur les jetons `--td-*` de `theme.css` dans `frontend/src/assets/theme/shadcn.css` : même bleu `#0051ff`, et le mode sombre suit l'attribut `theme-mode`.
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

## Outils communs (lot 3)

- **`<AppIcon name="…" />`** (`components/gs/AppIcon.vue`) : icône Lucide à partir d'un ancien nom `t-icon` (table `lib/iconMap.ts`). Pour les noms qui sont des données (menus, rôles, outils). Sans `size`, l'icône suit la police (1em), comme `t-icon`. Pour une icône fixe dans un nouvel écran, importer l'icône Lucide directement.
- **`confirmDialog({ title, body, confirmText, destructive, onConfirm })`** (`lib/confirm.ts`) : remplace `DialogPlugin.confirm` et `t-popconfirm`. Renvoie une promesse (`true` si confirmé). L'hôte `ConfirmHost` est monté dans `App.vue`.
- **`<GsTooltip content="…" side="right">`** (`components/gs/GsTooltip.vue`) : remplace `<t-tooltip :content placement>`. `TooltipProvider` est dans `App.vue`.
- **`tagVariant(theme)`** (`lib/tagVariant.ts`) : thème `t-tag` → variante de `Badge`.
- **`toast`** (`vue-sonner`) remplace `MessagePlugin` : `toast.success`, `toast.error`, `toast.warning`, `toast.info`.
- **Cohabitation** : les fenêtres shadcn (dialogue, menu, popover, info-bulle…) sont en `z-[3000]`, au-dessus des tiroirs et dialogues TDesign. Si un dialogue shadcn contient un menu TDesign, ajouter `@interact-outside="keepTdesignOverlays"` (`lib/overlay.ts`) pour qu'un clic dans ce menu ne ferme pas le dialogue.
- **Garde-fou** : chaque fichier migré est ajouté à `src/lib/migratedScreens.test.ts`, qui échoue s'il contient encore `<t-…>` ou un import `tdesign`.

## Blocs et éléments prêts à l'emploi

Copiés dans le front pour être réutilisés au fil de la migration (rien n'est encore branché sur un écran : tant qu'un fichier n'est pas importé, il n'entre pas dans le bundle).

| Dossier | Contenu | Source |
| --- | --- | --- |
| `src/components/ai-elements/` | Patterns d'interface IA : chat, message, prompt-input, sources, inline-citation, reasoning, chain-of-thought, tool, plan, task, queue, confirmation, model-selector, context, attachments, audio-player, speech-input… | [vuepont/ai-elements-vue](https://github.com/vuepont/ai-elements-vue) (Apache 2.0) |
| `src/components/elevenlabs/` | Éléments voix et audio : orb, waveform, live-waveform, bar-visualizer, voice-button, voice-picker, mic-selector, conversation, conversation-bar, transcript-viewer, audio-player… | [vuepont/elevenlabs-ui-vue](https://github.com/vuepont/elevenlabs-ui-vue) (MIT) |
| `src/components/blocks/elevenlabs/` | Blocs complets : voice-chat 01 à 03 (agent ElevenLabs, `VITE_ELEVENLABS_AGENT_ID`), music-player 01 et 02, speaker | idem |
| `src/components/blocks/shadcn/` | Blocs shadcn-vue : login 01 à 05, signup 01 à 05, OTP 01 à 05, sidebar 01 à 16, dashboard-01, products-01 | unovue/shadcn-vue `d1bf1b3` (MIT) |

- Ces dossiers sont dans les `@source` de `shadcn.css`.
- Les textes de ces blocs sont en anglais et en dur : quand on en branche un sur un écran, on passe ses textes par `vue-i18n`.
- Les blocs voice-chat parlent directement à un agent ElevenLabs depuis le navigateur. Avant de les brancher, décider comment on obtient l'accès (agent public, ou URL signée fournie par le backend), sans jamais mettre de clé API dans le front.
- La skill Claude Code shadcn-vue est dans `.claude/skills/shadcn-vue/` (MIT) : elle donne à l'agent les règles de composition et la CLI.

## Ordre de migration

| Lot | Contenu |
| --- | --- |
| 1 | Socle : bibliothèque, Tailwind, jetons, règle (ce document) |
| 2 | Connexion, inscription et choix de l'espace (`views/auth/`), notifications `vue-sonner` (`toast`) à la place de `MessagePlugin` |
| 3 | Coque du back office : barre latérale, en-tête, tiroir mobile (`views/platform/`), menu du compte, notifications, palette ⌘K, envois en cours, création d'espace et invitations |
| 4 | Pilotage (coûts et usage, évaluations, retours des utilisateurs) |
| 5 | Bases de connaissances et documents |
| 6 | Agents, automatisations, intégrations |
| 7 | Paramètres et administration |
| 8 | Chat (le plus gros morceau) et bulle intégrée (`embed`) |
| 9 | Retrait de TDesign (fait le 14 nov. 2026) |

## Vérifications avant chaque PR

Depuis `frontend/` : `npm test`, `NODE_OPTIONS=--max-old-space-size=6144 npx vue-tsc --build` (ou `npm run type-check`) et `npm run build`.
**Attention** : `npx vue-tsc --noEmit` lancé à la racine de `frontend/` ne vérifie **aucun** fichier (le `tsconfig.json` racine n'a que des références) ; c'est ce qui a laissé passer 65 erreurs pendant les lots 4 à 7.
`vue-tsc` ne voit pas non plus les erreurs d'analyse des gabarits : les compiler avec `@vue/compiler-sfc` (`parse` puis `compileTemplate`).

La landing publique est dans `website-docs/landing/` (Vue 3 + Vite + shadcn-vue, pré-rendue, depuis #77) : elle n'utilise pas TDesign.

## Correspondances TDesign → shadcn-vue

À appliquer partout de la même façon (lots 4 à 8). La logique des écrans ne change pas : seule l'interface change.

| TDesign | shadcn-vue / GsKnora | À savoir |
| --- | --- | --- |
| `t-icon name="x"` | `<AppIcon name="x" />` ou icône Lucide importée | `lib/iconMap.ts` couvre tous les noms utilisés ; `size` en px ou `1em` |
| `t-button` | `Button` | `theme="primary"` → défaut ; `variant="outline"` → `outline` ; `variant="text"` → `ghost` ; `theme="danger"` → `destructive` (ou `ghost` + `text-destructive`) ; `size="small"` → `sm` ; bouton icône seule → `size="icon"` / `icon-sm` + `aria-label` ; `:loading` → `<Spinner />` + `:disabled` |
| `t-tooltip` | `GsTooltip` | `placement` → `side` |
| `t-tag` | `Badge` + `tagVariant(theme)` | |
| `t-input` | `Input` (préfixe/suffixe : `InputGroup`) ; recherche → `GsSearchInput` | `clearable` → bouton `XIcon` dans le groupe ; les événements natifs reçoivent l'événement, pas la valeur ; `ref.focus()` → `ref.$el.focus()` |
| `t-textarea` | `Textarea` | `autosize` → `min-h-*` / `max-h-*` |
| `t-input-number` | `Input type="number"` + `v-model.number` | ou `NumberField` |
| `t-select` + `t-option` | `GsSelect` (options `{ label, value }`, `clearable`) ou `Select` / `SelectItem` | `GsSelect` accepte la valeur vide, les nombres et les booléens ; `filterable` → `GsSearchSelect` ; `multiple` / `creatable` → `GsMultiSelect` |
| `t-switch` | `Switch` (`v-model`) | |
| `t-checkbox` | `Checkbox` (`v-model`, booléen) + `Label` | |
| `t-radio-group` / `t-radio-button` | `ToggleGroup type="single"` (boutons) ou `RadioGroup` (ronds) | `ToggleGroup` peut être vidé : ignorer une valeur vide |
| `t-slider` | `Slider` | la valeur est un tableau : `[v]` |
| `t-date-picker` / `t-date-range-picker` | `Input type="date"` (deux pour une période) | sélecteur natif, adapté à l'iPhone |
| `t-popup` | `Popover` | |
| `t-dropdown` | `DropdownMenu` | |
| `t-dialog` | `Dialog` (fenêtre) | |
| `t-drawer` | `Sheet` | `@open-auto-focus.prevent` si le premier champ ne doit pas prendre le curseur |
| `t-popconfirm`, `DialogPlugin.confirm` | `GsConfirm` (enveloppe le déclencheur) ou `confirmDialog()` (`lib/confirm.ts`) | `GsConfirm` : `content`, `confirm-text`, `destructive`, `@confirm` |
| `MessagePlugin.*` | `toast.*` (`vue-sonner`) | |
| `t-table` | `Table` (`TableHeader`, `TableRow`, `TableCell`, `TableEmpty`) | ligne dépliable : seconde `TableRow` avec `colspan` |
| `t-pagination` | `GsPagination` | |
| `t-loading` | `Spinner` (ou `Skeleton` pendant un chargement de liste) | |
| `t-skeleton` | `Skeleton` | |
| `t-empty` | `Empty` | |
| `t-alert` | `Alert` | |
| `t-link` | `Button variant="link"` ou `<a>` | |
| `t-form` / `t-form-item` | `<form>` + `Label` + champ (ou `Field`) | |
| `t-image-viewer` | `Dialog` avec l'image | |

## Inventaire complet (13 nov. 2026)

Environ 200 fichiers contiennent encore du TDesign, répartis ainsi :

| Lot | Contenu | Fichiers (env.) |
| --- | --- | --- |
| 5 | Bases de connaissances : liste, détail, documents, wiki, FAQ, galerie, réglages d'une base, recherche ; aperçus de documents et d'images, éditeur manuel, suivi du traitement ; composants de listes partagés (`page-kit`, barre d'outils, tri, état vide) | ~62 |
| 6 | Agents, automatisations, intégrations, Boîte à outils, Productions, Espaces partagés, Espace IA (guides, modèles d'automatisation), panneau Assistant, partage d'agent, canal de messagerie, bulle à intégrer, guides de découverte | ~40 |
| 7 | Paramètres (28 rubriques et la fenêtre), administration (utilisateurs, catalogue de modèles, journal d'audit, files, clés API de la plateforme), fiche du modèle, avatar, modèles de prompt | ~47 |
| 8 | Chat, toutes les conversations, création de chat, pièces jointes, sources, voix (dictée, lecture, conversation vocale), bulle intégrée ; avec `components/ai-elements/` | ~48 |
| 9 | Retrait de TDesign : démarrage, traductions TDesign, icônes, notifications des utilitaires | ~12 |

## Reconstruction des écrans (à partir du 14 nov. 2026)

La migration a retiré TDesign, mais 255 fichiers `.vue` gardaient leur habillage Less hérité de WeKnora (cartes maison, boutons, tailles). On reconstruit maintenant les écrans en vrais composants shadcn-vue, un groupe d'écrans par PR, en supprimant leur Less.

Règles de chaque lot :

- `Card`, `Button`, `Badge`, `Table`, `Sheet`, `Tabs`, `Empty`… et des classes Tailwind ; icônes Lucide importées directement.
- **Jetons shadcn uniquement** (`bg-card`, `text-muted-foreground`, `border`, `rounded-lg`, ou `var(--primary)` dans le peu de CSS qui reste). Jamais de `--td-*`, de `--app-radius-*` ni de couleur en dur : c'est ce qui permet au thème choisi par l'espace de s'appliquer à l'écran.
- Le CSS qui reste (états actifs, sélecteurs `:deep`) est en CSS simple, sans Less.

| Lot | Écrans | État |
| --- | --- | --- |
| R1 | Accueil du chat (questions suggérées : `components/chat/SuggestedQuestions.vue`), zone de saisie (`Input-field.vue`, boutons micro et voix), page Conversations et `page-kit` (en-tête, liste, état vide) | PR ouverte |
| R2 | Fil de conversation : messages, cartes d'approbation, en-tête du chat | à faire |
| R3 | Bases de connaissances et documents | à faire |
| R4 | Agents, automatisations, intégrations | à faire |
| R5 | Paramètres | à faire |
