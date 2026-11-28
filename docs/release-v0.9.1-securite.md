# WeKnora v0.9.1 : correctifs de sécurité repris dans GsKnora

Branche `amont/weknora-0.9.1-securite`, partie de `origin/main` (`9c9b3d37b`). Le socle contient déjà
WeKnora `v0.9.0`, et `v0.9.0..v0.9.1` compte 356 commits hors fusions. Cette passe ne reprend que les
**correctifs de sécurité**. Les fonctionnalités viendront dans une autre passe.

Méthode : liste des commits `v0.9.0..v0.9.1` filtrée par mots-clés (sécurité, isolation, limites de taille,
jetons, chiffrement, dépendances…), puis lecture de chaque diff. Chaque commit est repris avec
`git cherry-pick`, du plus ancien au plus récent, et garde la mention `(cherry picked from commit …)`.
Les conflits sont résolus en gardant ce qui est propre au socle : écrans shadcn-vue, `vue-sonner` au lieu de
TDesign, textes en français, retrait des services chinois, numérotation des migrations.

## Commits repris

« Repris » : appliqué tel quel. « Adapté » : appliqué avec des changements pour le socle (détail dans le message
du commit).

| PR amont | Commit amont | Sujet | Statut |
| --- | --- | --- | --- |
| #4802 | `b0ce7ebf3` | Corps de l'import FAQ par lot plafonné avant lecture | Adapté : message d'erreur en français |
| #4800 | `75fca67c1` | Corps des requêtes de chat plafonné (routes ouvertes aux visiteurs du widget) | Adapté : message d'erreur en français |
| #4717 | `8dc8ada74` | Réponses des plateformes de messagerie bornées en taille | Adapté : seuls Mattermost et Telegram (DingTalk, Feishu, QQ Bot, WeChat, WeCom et Yunzhijia sont retirés du socle) ; WhatsApp et Slack lisaient déjà avec une limite |
| #4398 | `171060f76` | Réponses JSON des moteurs d'analyse et extraits d'erreur bornés | Adapté : MinerU Cloud, PaddleOCR-VL Cloud et WeKnora Cloud, retirés du socle, ne sont pas repris |
| #4929 | `c54b5d145` | `audit_logs.actor_user_id` élargi à 64 caractères (actions du widget et des points MCP perdues du journal d'audit) | Adapté : migration renumérotée |
| #4992 | `4cca10fb3` | Réponses réussies bornées en taille dans le SDK Go | Repris |
| #4990 | `569a942f9` | Résumé de secours du compactage borné | Repris |
| #4876 | `41950b53f` | Corps du chat des visiteurs du widget plafonné avant sa réécriture | Repris |
| #4957 | `cfc55f3b7` | Un ancien rafraîchissement de jeton ne touche plus une nouvelle session | Repris |
| #4685 | `d80464998` | Métadonnées d'un événement isolées entre gestionnaires concurrents (écriture concurrente fatale) | Adapté : conflit résolu en gardant les intercepteurs d'événements du socle |
| #4919 | `8c51520c1` | Réponse Stream Load de Doris bornée | Repris |
| #4910 | `6c9f2af3c` | Contenu des URI `data:` masqué dans les journaux de requêtes | Repris |
| #4857 | `9b1151410` | Entrées d'indexation générées bornées pendant l'import (fenêtres de 200 morceaux) | Repris |
| #5209 | `20f6f724f` | Dernier modèle de chat mémorisé par utilisateur et non par navigateur | Adapté : test passé de TDesign à vue-sonner |
| #5450 | `26d062e35` | Sans mode de sélection MCP, l'agent n'a accès à aucun service MCP (avant : à tous) | Repris |
| #5067 | `a124732db` | Conversations de messagerie séparées par utilisateur et par fil | Adapté : migrations renumérotées, test passé de Feishu à Slack |
| #5041 | `20bee1c1c` | Sessions d'édition des automatisations isolées | Adapté : correction appliquée à la main sur l'éditeur shadcn-vue, test avec les remplaçants shadcn |
| #5044 | `f1d78e07b` | Chargements de l'éditeur de documents manuels isolés | Adapté : test avec les remplaçants shadcn et vue-sonner |
| #5059 | `93a902f1a` | Pièces jointes isolées lors d'un changement de conversation | Adapté : import vue-sonner gardé, test monté sans TDesign |
| #5743 | `9363f33dc` | Résumé de secours borné aussi pour un tour découpé | Repris |
| #5833 | `62185f03c` | Dépendance Rust `zip` 9.0.4 → 9.0.5 dans anydoc (RUSTSEC-2026-0548) | Repris |
| #5751 | `032c67f30` | Le SDK Go refuse une réponse JSON suivie de données en trop | Repris |

Total : 22 commits, 9 repris tels quels et 13 adaptés.

## Commits écartés

| PR amont | Commit amont | Sujet | Raison |
| --- | --- | --- | --- |
| #5349 | `f446e0c21` | Rappels Feishu chiffrés avec un bloc AES incomplet refusés | L'adaptateur Feishu est retiré du socle |
| #5546 | `e9764e52a` | Parcours du sommaire Yuque borné en profondeur | Le connecteur Yuque est retiré du socle |
| #5124 | `27e7edf14` | ACL `public-read` retirée des écritures OBS | Le stockage Huawei OBS est retiré du socle |
| #5117 | `3b2186b68` | Corps du mode d'approbation de l'hôte plafonné | Corrige la route d'approbation de l'hôte (Lite, #5050), une fonctionnalité de v0.9.1 absente du socle : à reprendre avec elle |
| #5773 | `9a762d95a` | Décalages négatifs ramenés à 0 dans `GetEvents` | Le décalage vient du code, jamais de la requête : correction de robustesse, pas de sécurité |
| #5550 | `0cd0d8530` | Test SSRF des pièces jointes Notion sans réseau | Ne change que le test, pas la protection |
| #4818 | `b09364363` | PKCE S256 pour OIDC, en option | Nouvelle fonctionnalité de durcissement, désactivée par défaut : à reprendre avec les fonctionnalités |
| — | `4374bf340` | Administrateur système promu dès l'inscription | Fonctionnalité de confort, pas un correctif |
| #4785, #5035, #5047, #5050 | — | Bureaux isolés par session, coffre chiffré des identifiants du bac à sable, approbations par session (Lite) | Fonctionnalités : à reprendre avec elles |
| #5578 | `2b964af2c` | Mise en évidence des mots recherchés sans réécrire le balisage | La sortie était déjà échappée : correction d'affichage |
| #5119 | `b6d535fc8` | Contexte de la page hôte retiré avant « enregistrer dans la base » | Correction fonctionnelle du widget |
| #5196, #4877, #5292, #5590 | — | Marge nginx, message de pièce jointe trop grosse, pages d'erreur HTTP à l'import, délai PaddleOCR Cloud | Pas de la sécurité, ou service retiré |

Aucune autre mise à jour de dépendance pour une faille dans cette version : `go.mod` ajoute seulement
`goldmark` et `go-difflib` en direct, et `frontend/package.json` ne change que de numéro de version.

## Migrations ajoutées

Le socle utilisait déjà les numéros 000135 à 000146 (PostgreSQL) et 000053 à 000063 (SQLite). Les migrations
amont sont donc renumérotées, sans toucher aux numéros existants :

| Amont | Socle | Contenu |
| --- | --- | --- |
| `versioned/000135_audit_log_actor_width` | `versioned/000147_audit_log_actor_width` | `audit_logs.actor_user_id` en `VARCHAR(64)`. Rien en SQLite, qui n'applique pas la longueur des `VARCHAR` |
| `versioned/000137_im_session_mode_indexes` | `versioned/000148_im_session_mode_indexes` | Index unique `idx_channel_lookup` limité aux lignes sans fil (`thread_id = ''`) |
| `sqlite/000053_im_session_mode_indexes` | `sqlite/000064_im_session_mode_indexes` | Mêmes index en SQLite, avec `agent_id` comme en PostgreSQL |

Les correspondances de conversations existantes ne sont pas modifiées. Le retour arrière de 000148 et 000064
échoue au lieu de supprimer des conversations si un même utilisateur a ouvert plusieurs fils.

Changement de comportement à connaître (#5450) : un agent dont `mcp_selection_mode` est vide n'a plus accès
aux services MCP. Avant, le serveur lui donnait accès à tous les services MCP de l'espace, alors que l'interface
affichait déjà « aucun ». Les agents repris des anciens réglages d'espace ont `all` écrit en base
(migration 000006) et ne changent pas. En revanche, les agents intégrés de `config/builtin_agents.yaml` ne
précisent pas ce mode : sans réglage enregistré, ils n'utilisent plus MCP. Pour qu'un agent utilise MCP, il faut
choisir « tous » ou « choisis » dans ses réglages.

## Tests

| Vérification | Résultat |
| --- | --- |
| `CGO_ENABLED=1 go build -tags sqlite_fts5 ./cmd/... ./internal/...` | OK |
| `go vet` sur les 14 paquets touchés (dont `client`) | OK |
| `go test -count=1` sur `client`, `internal/agent/compaction`, `internal/application/service`, `internal/application/repository/retriever/doris`, `internal/database`, `internal/event`, `internal/handler`, `internal/handler/session`, `internal/im`, `internal/im/mattermost`, `internal/im/telegram`, `internal/infrastructure/docparser`, `internal/middleware`, `internal/types` | Tous OK |
| `go test -race ./internal/event/` | OK |
| `gofmt -l` et `git diff --check` sur les fichiers modifiés | Rien à signaler |
| Tests de migration PostgreSQL (`WEKNORA_MIGRATION_TEST_POSTGRES_DSN`, base ParadeDB `v0.25.11-pg17` jetable) | Nouveaux tests OK (`TestPostgresAuditLogActorUserIDFitsSyntheticPrincipals`, `TestPostgresIMSessionModeIndexes`). Un seul échec, `TestPostgresMigrationsServeAgentHistory`, qui échoue de la même façon sur `main` (voir plus bas) |
| Tests front (`tsx --test` / `node --test`) : `authRefresh`, `useSkillInstallerModel`, `automationEditorLifecycle`, `automationInteractions`, `manualKnowledgeLoading`, `AttachmentUpload.mounted`, `AttachmentUpload.session` | 20, 11, 12, 16, 9, 5 et 11 tests OK |
| `npm run type-check` (`vue-tsc --build`) | OK |

Échecs qui existaient déjà sur `main` (vérifiés sur `origin/main` avec la même base) :

- `TestSQLiteMigrationsCreateVersionedSchema`, `TestSQLiteMigrationsUpgradeV4PreservesData`,
  `TestSQLiteMigrationsUpgradeV16AddsSessionForkColumns` et `TestSQLiteSandboxAllocationMigrationRollsBack` :
  `expected: 61, actual: 63`. La constante du test était restée à 61 alors que `main` en est à la migration
  SQLite 63. Elle passe à 64 avec la nouvelle migration, et ces quatre tests passent.
- `TestPostgresMigrationsServeAgentHistory` (seulement avec une base PostgreSQL) : `Should be zero, but was 1 —
  the down migration drops the index`. Le test annule la dernière migration en pensant que c'est celle de
  l'index `idx_messages_session_created_id`, mais ce n'est plus vrai depuis les migrations propres au socle.
  Ce test n'est pas corrigé ici.

Non vérifié ici : la compilation d'anydoc avec le nouveau `Cargo.lock`. Elle demande la copie corrigée
d'anydoc que crée `scripts/build-anydoc-lib.sh`, et se fera à la prochaine construction des images.

## Parties front à refaire plus tard

Aucune. Les quatre correctifs front (#4957, #5041, #5044, #5059) et #5209 touchent des fichiers qui existent
dans le socle. Ceux qui étaient déjà passés en shadcn-vue ont reçu la correction à la main, et leurs tests
utilisent les remplaçants shadcn et vue-sonner. Aucun composant `<t-…>` n'est ajouté.
