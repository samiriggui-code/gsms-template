# WeKnora v0.9.1 : nouveautés reprises dans GsKnora

Branche `amont/weknora-0.9.1-nouveautes`, partie de `amont/weknora-0.9.1-securite` (PR #110, correctifs de
sécurité, voir [release-v0.9.1-securite.md](./release-v0.9.1-securite.md)). Les deux branches s'empilent : cette
passe ne reprend que des **fonctionnalités** choisies de `v0.9.0..v0.9.1`, et deux correctifs liés.

Méthode : chaque commit amont est repris avec `git cherry-pick -n`, du plus ancien au plus récent, lu, adapté puis
validé avec un message en français qui garde la mention `(cherry picked from commit …)`. Les conflits sont résolus en
gardant ce qui est propre au socle : écrans shadcn-vue (aucun composant `<t-…>`), `vue-sonner` au lieu de
`MessagePlugin`, textes en français puis en anglais, services chinois retirés, « GsKnora » au lieu de « WeKnora »
dans l'interface.

« Repris » : appliqué tel quel. « Adapté » : appliqué avec des changements pour le socle. « Partiel » : seule une
partie est reprise. « Déjà là » : le socle l'avait déjà.

## Fonctionnalités

| # | Fonctionnalité | PR amont | Commits amont | Statut | Commit socle |
| --- | --- | --- | --- | --- | --- |
| 1 | Recherche par image (image seule ou avec texte) par l'API `knowledge-search` | #4823, #4921 | `13d03d624`, `a1661e388` | Repris (doc de l'API en français) | `f92090ba9`, `8af289e74` |
| 2 | Recherche globale (Ctrl+K) : ouvrir le passage trouvé dans le document | #5177 | `503abdb4a` | Déjà là (`d9a74e228`, 9 nov.) | — |
| 2 | Recherche : les sous-morceaux d'un même parent n'occupent qu'une place du top-k | #4740 | `8cf6ba572` | Adapté : doc en français | `eae537fc4` |
| 3 | Citations : nom de la base de connaissances d'origine sous le titre | #5343 | `21f528568` | Adapté : `AppIcon` au lieu de `t-icon`, test sans TDesign | `48c0c5ea4` |
| 4 | Un document reste consultable pendant sa réanalyse | #5024 (+ prérequis #5377) | `60eafa747`, `0831c185f`, `fb2afd44a` | Adapté (voir plus bas) | `f370acfc2`, `5d7a825b9`, `eba3ca40b` |
| 5 | Découpage : la limite de jetons devient un plafond strict | #5181 | `26723dca3` | Repris | `6d308e0cc` |
| 6 | Progression par document (import et Wiki), échecs passés, lancement du Wiki en attente par document ou par lot | #4732, #5895 | `2d1cd2712`, `89cb4ba6e` | Adapté : écran refait en shadcn-vue | `fa012615e`, `6b474b925` |
| 7 | MinerU auto-hébergé analyse les XLSX | #5039 | `80f35a618` | Adapté : un test d'un autre commit amont retiré | `ed8436b87` |
| 8 | Le compte de l'administrateur prévu devient admin système dès l'inscription | #5712 | `4374bf340` | Adapté : doc en français et en anglais | `935963613` |
| 9 | Taille du pool PostgreSQL réglable (`DB_MAX_OPEN_CONNS`) | #4349 | `4cfb929df` | Déjà là (`e7e399e52`, 30 oct.) | — |
| 10 | PKCE S256 en option pour OIDC | #4818 | `b09364363` | Repris, désactivé par défaut | `3f4674c50` |
| 14 | Outils MCP enregistrés revérifiés quand le serveur change | #5624 | `496ff33dd` | Partiel (voir plus bas) | `2edc67b64` |
| 15 | Arrêter une tâche arrête aussi le compactage du contexte | #5818 | `a73c66481` | Repris | `777e48768` |
| 16 | Lite : validation des actions par conversation (« Me demander » / « Valider pour moi »), autorisation limitée à un fichier | #5050 | `02e30e9f5` | Adapté : écrans en shadcn-vue | `4760bd3d3` |
| 16 | Lite : corps de la requête du mode de validation plafonné | #5117 | `3b2186b68` | Adapté : message en français | `11d21fa01` |
| — | Source de données : un refus faute de VLM ou d'ASR est définitif | #5106 | `735b927e1` | Adapté : messages français gardés | `33b03bbe8` |
| — | `IsImageType` insensible à la casse | #5371 | `f59bc1cc3` | Repris | `14a644d32` |

Le commit `4d01611c2` ajoute la description de ces nouveautés aux pages du socle (`website-docs/`).

### Détail des adaptations

- **#4823 / #4740 (recherche)** : le champ `query` n'est plus obligatoire si `query_image` est fourni (base64 ou URI
  `data:`, PNG, JPEG, WebP ou GIF, 8 Mo au plus). Une image illisible ou d'un autre type renvoie 400. Une recherche
  par image demande un modèle d'embedding multimodal ; si l'embedding de l'image échoue, la recherche échoue au lieu
  de renvoyer des résultats texte (#4921). `parent_slot_aggregation` (faux par défaut) est décrit dans
  `website-docs/04-api/02-api-chat.md`.
- **#5024 (réanalyse sans coupure)** : il dépend de #5377 (moteur d'analyse vérifié avant la réanalyse), repris
  avant lui, sans la lecture des identifiants WeKnora Cloud (retiré du socle) et avec un message d'erreur en français.
  Le test de bout en bout de `fb2afd44a` appelle `processSearchResults` sans le paramètre `primaryLimit`, qui vient de
  commits amont non repris (#5359, #5424). Les deux correctifs Lite qui suivent dans l'amont (`c0ad1d0ce`,
  `5dec105bf` : copie de base et déplacement de document sans Redis) ne font pas partie de #5024 et ne sont pas repris.
- **#4732 / #5895 (progression des documents)** : le serveur est repris tel quel (`/system/admin/runtime/documents*`).
  L'écran amont (TDesign) est refait en shadcn-vue dans `frontend/src/views/system/DocumentProgress.vue`, avec les
  composants du socle (`GsDataTable`, `GsConfirm`, `GsSearchInput`, `GsSelect`, `GsPagination`, `NumberField`,
  `Tabs`, `SettingDrawer`) : onglet « Progression des documents et du Wiki » dans Paramètres → Files de tâches. Le
  tableau défile horizontalement sur téléphone et la barre d'outils se replie sous 860 px. Le socle n'a pas de Wiki
  « manuel seulement » (#4707, non repris) : la progression utilise `IsWikiEnabled()` au lieu de
  `IsWikiAutoGenerateEnabled()`, et le cas de test « base à Wiki manuel » n'est pas repris (les autres cas du test
  le sont).
- **#5050 (Lite)** : tout le serveur (bac à sable local, validation automatique `internal/agent/hostreview`, appels
  isolés aux modèles, route `/sessions/:id/host-approval-mode`, lecture de la configuration de Lite depuis le dossier
  de l'exécutable) est repris sans conflit. Le sélecteur de mode (`HostApprovalModeSelect.vue`, `DropdownMenu`),
  la trace de validation automatique (`HostReviewRecord.vue`), le réglage par défaut
  (`HostApprovalDefaultSetting.vue`, `ToggleGroup`) et la carte d'écriture de fichier (dans la carte d'approbation
  déjà migrée) sont en shadcn-vue. Les nouveaux fichiers sont ajoutés à `migratedScreens.test.ts`, et le sélecteur
  à la liste `@source` de `shadcn.css`. Le texte amont « WeKnora wants to access… » devient « GsKnora… ». Le motif
  « dangerous » est retiré, comme dans l'amont.
- **#5624 (MCP)** : le champ `secretHandles` du coffre d'identifiants du bac à sable (#5047, non repris) et la ligne
  `WEKNORA_MCP_ASK_TIMEOUT` (#4657, non repris) ne sont pas repris.
- **#5039 (MinerU XLSX)** : le test `TestMinerUV1APIError_LongNonJSONBodyStaysValidUTF8`, présent dans le conflit,
  vient d'un autre commit amont absent du socle ; il n'est pas repris.
- **#5712 (admin à l'inscription)** : ce n'est pas « le premier compte inscrit » qui devient administrateur, mais le
  compte dont l'e-mail est `WEKNORA_BOOTSTRAP_SYSTEM_ADMIN_EMAIL`, et seulement tant qu'aucun administrateur système
  n'existe. Sans la variable, rien ne change.

## Réglages et valeurs par défaut

| Variable | Défaut | Où | Effet |
| --- | --- | --- | --- |
| `OIDC_AUTH_PKCE_ENABLED` | `false` | `.env.example`, `docker-compose.yml`, `config.oidc_auth.pkce_enabled` | PKCE S256 pour les fournisseurs d'identité qui l'exigent. Désactivé par défaut, comme dans l'amont |
| `WEKNORA_AGENT_MCP_DIRECTORY_MAX_AGE` | `1h` (actif) | `.env.example`, `docker-compose.yml`, `config.agent.mcp_directory_max_age_seconds` | Âge au-delà duquel un répertoire d'outils MCP est relu en arrière-plan. Négatif = jamais. La relecture sur changement de version du serveur ou sur appel refusé est toujours active |
| `DB_MAX_OPEN_CONNS` | vide (sans limite) | déjà dans le socle | Inchangé |
| `WEKNORA_BOOTSTRAP_SYSTEM_ADMIN_EMAIL` | vide | déjà dans le socle | Agit maintenant aussi à l'inscription |
| Mode de validation Lite | « Me demander » | préférences du bureau Lite, puis par conversation | « Valider pour moi » seulement si l'utilisateur le choisit |
| `parent_slot_aggregation` (API) | `false` | corps de `knowledge-search` | Option par requête |

Aucun réglage pour les citations, la réanalyse, le plafond de jetons, MinerU XLSX, le compactage et la progression
des documents : ils sont actifs d'office.

Docs mises à jour (français, et anglais quand la page existe) : configuration, démarrage rapide, administration de la
plateforme, API chat et système, MCP, découpage, analyse des documents, bases de connaissances, expérience de chat,
bac à sable (Lite).

## Migrations

Aucune. Aucun commit repris n'ajoute de migration (dernières du socle inchangées : PostgreSQL `000148`, SQLite
`000064`).

## Ce qui n'est pas repris

| Sujet | Raison |
| --- | --- |
| Wiki « manuel seulement » (#4707) | Fonctionnalité non choisie ; la progression des documents s'en passe |
| Coffre chiffré des identifiants du bac à sable (#5047), bureaux isolés par session (#4785, #5035) | Fonctionnalités non choisies ; #5624 et #5050 se reprennent sans elles |
| Délai du `ask` du serveur MCP intégré (#4657) | Non choisi ; seule sa ligne `.env.example` apparaissait dans le conflit |
| Copie de base et déplacement de document sans Redis en Lite (`c0ad1d0ce`, `5dec105bf`) | Hors de #5024 |
| Sélection des résultats après hydratation et révisions des morceaux (#5359, #5424) | Non choisis ; seul un test de #5024 en dépendait |
| Fichiers de langue chinois, japonais, coréen et russe | Absents du socle |

## Tests

| Vérification | Résultat |
| --- | --- |
| `CGO_ENABLED=1 go build -tags sqlite_fts5 ./cmd/... ./internal/...` | OK |
| `go vet -tags sqlite_fts5` sur les 34 paquets touchés | OK |
| `go test -tags sqlite_fts5 -count=1` sur les 34 paquets touchés (dont `cmd/desktop`, `cmd/server`, `docs`, `internal/agent/...`, `internal/localsandbox/...`, `internal/application/service`, `internal/handler/...`, `internal/router`, `internal/mcp`, `internal/infrastructure/chunker`, `internal/infrastructure/docparser`, `internal/models/api/...`) | Tous OK, y compris les tests de bout en bout de la réanalyse (SQLite + sqlite-vec) |
| `gofmt -l` et `git diff --check` sur les fichiers modifiés | Rien à signaler |
| `npm test` (`tsx --test`, tout le front) | 2 842 tests : 2 841 OK, 1 ignoré, 0 échec |
| Nouveaux tests front : `DocumentProgress.test.ts` (8), `hostApprovalMode.test.ts`, `hostApproval.test.ts`, `ChatReferenceSourceView.test.ts`, `GlobalCommandPalette.source.test.ts`, `migratedScreens.test.ts` | OK |
| `npm run type-check` (`vue-tsc --build`) | OK |
| Compilation des gabarits (`@vue/compiler-sfc`) des 10 fichiers `.vue` touchés | OK |
| Tests de migration | Sans objet (aucune migration) |

Non vérifié ici : l'écran à 390 px dans un vrai navigateur (la mise en page suit les règles du socle : tableau qui
défile, barre d'outils repliée), et la validation automatique de Lite avec un vrai modèle sur macOS (Seatbelt).
