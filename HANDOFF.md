# Handoff — GsKnora (1er nov. 2026, mis à jour en fin de nuit)

> **Chantier en cours (9 nov.) :** brancher GsKnora sur des apps et combler les manques. Voir [docs/handoff/2026-11-09-manques-a-combler.md](docs/handoff/2026-11-09-manques-a-combler.md), branche `feat/chantier-manques-template`.

Dépôt de travail : **samiriggui-code/gsms-template** (fork WeKnora), **privé depuis le 1er nov.** (médias sous licence Metronic). Forks sources (lecture seule) : `samiriggui-code/WeKnora`, `samiriggui-code/TencentDB-Agent-Memory` (branche `feat/server_team@ecc01a5`).

## 1. En bref

- **Dans main :**
  - **Base (jusqu'à #30)** : WeKnora importé, audit, interface et serveur en français par défaut et anglais en second (#25), homepage unifiée dans `website-docs/` (#27), retrait de `textract`/ebooklib (#28), images construites depuis ce repo (#29), infos de build (#30).
  - **#31 — Réunions** : connecteurs **Microsoft Teams, Zoom et Google Meet** à la place de Tencent Meeting, qui a été retiré parce que c'est un service chinois que personne n'utilise ici. Voir [ADR 002](docs/adr/002-meetings-connectors.md).
  - **#32 — Mémoire, lot 1** : **mémoire partagée d'équipe et d'agent**, réglable par espace.
  - **#33 — Mémoire, lot 2** : **fiches de projet et thèmes automatiques**.
  - **#35 — Nom de l'assistant** : l'accueil du chat affiche le nom choisi (`assistant-config.display_name`, ex. « Eve ») au lieu de « WeKnora ».
  - **#36 — Avatars et illustrations** : bibliothèque de médias, avatar utilisateur (photo chargée ou avatar de la galerie), illustrations claires et sombres dans les états vides.
  - **#37 — `.env` en anglais** : commentaires de `.env.example` et `.env.lite.example` traduits, plus de chinois.
- **Déployé :** le VPS (`/opt/global-it-ss`, projet Compose `globalitss`) tourne sur `473bd9d81`, donc **avec #31 à #37** : images reconstruites le 1er nov. vers 02:25 (heure de Paris), base migrée de 134 à 137, sauvegarde préalable dans `backups/globalitss-20261101T012131Z.sql.gz`. Vérifié le 1er nov. après-midi : www, /docs/ et app.global-it-ss.com répondent 200, médias servis, aucune erreur fatale dans les journaux. `SYSTEM_AES_KEY` : la clé du VPS faisait 64 caractères (générée avec `openssl rand -hex 32`), donc le backend l'ignorait et ne chiffrait rien. La base ne contenait aucune valeur chiffrée ni aucun modèle. Le 1er nov., la seule ligne `SYSTEM_AES_KEY` a été remplacée par une clé de 32 caractères (`openssl rand -hex 16`), après une copie dans `.env.bak.20261101T131707Z`, puis le conteneur `app` a été recréé. **Cette clé ne doit plus changer** : la perdre rend irrécupérables les secrets chiffrés avec elle.
- **Accès du VPS au dépôt privé :** clé de déploiement en lecture seule `/root/.ssh/gsms_template_deploy`, déclarée sur GitHub (« VPS global-it-ss (lecture seule) »). L'alias SSH `github-gsms-template` est dans `/root/.ssh/config`, et le remote `origin` de `/opt/global-it-ss` pointe sur `git@github-gsms-template:samiriggui-code/gsms-template.git`. `git ls-remote` testé OK : le prochain `git pull` fonctionnera.
- **À faire en priorité :** voir §6.
- **Marque :** la plateforme s’appelle **GsKnora** (« GS » de GSMS + « Knora », sur le modèle de WeKnora). Branche `feat/marque-gsknora` : nom visible dans l’interface (toutes les langues), l’assistant intégré, les prompts, la doc et le README ; page [Licences et crédits](website-docs/01-getting-started/07-licences-credits.md). Les noms techniques (`weknora`, `WEKNORA_*`, `X-WeKnora-Signature`, module Go, images Docker) ne changent pas.

- **Report depuis la première appli bâtie sur le socle** (branche `feat/report-depuis-qualiopi`) : sauvegardes (`deploy/sauvegardes.md`), canal WhatsApp, conversation vocale, nom de l'assistant, masquage des intégrations propres à la Chine (`SHOW_CHINA_INTEGRATIONS`), dictionnaire de prononciation (vide, `RegisterPronunciations` / `RegisterDictationFixes`), Espace IA et briefs (`frontend/src/views/espace-ia/`), composants de page (`frontend/src/components/page-kit/`), conversations rangées (`frontend/src/views/conversations/`). Migration `000138` (SQLite `000055`).
- **Fournisseurs de base, à garder disponibles et visibles :** **Ollama** (source locale des modèles et page Paramètres → Ollama), **l'API Claude d'Anthropic** (fournisseur `anthropic`, en tête de liste) et **ElevenLabs** (fournisseur `elevenlabs`, voix et transcription). Le masquage de la Chine ne les touche pas (`frontend/src/config/hiddenFeatures.ts`).

## 2. Travail du 31 oct. au 1er nov. (avec Claude)

| Sujet | Ce qui a été fait | Reste à faire |
| --- | --- | --- |
| **Ménage des PR** | #3 et #10 fusionnées ; #8, #13 et #16 fermées (obsolètes) ; handoff mis à jour (#26) | — |
| **Réunions (#31)** | Paquet `internal/meetings/` avec une interface `Provider` et trois clients (Teams via Graph délégué : agenda → `onlineMeetings` → `transcripts` ; Zoom : enregistrements cloud ; Google Meet : Meet REST API v2). OAuth standard, jetons chiffrés, import horaire sans doublon. Écran **Paramètres → Intégrations → Réunions** sur le modèle des canaux de messagerie : panneau en 4 étapes (plateforme, application, compte, import), identifiants d'application saisis dans l'interface, connexion dans une fenêtre surgissante. Doc : `website-docs/03-features/29-meetings.md` | Déclarer une vraie application chez Microsoft, Zoom ou Google et **tester avec de vrais comptes** : les trois clients n'ont été testés que contre des serveurs simulés |
| **Mémoire lot 1 (#32)** | Portées partagées **Équipe** et **Par agent**, chacune désactivée, sur demande ou automatique, avec validation admin optionnelle, capacité et budget de rappel. « Retiens pour l'équipe : … » et « Retiens pour cet agent : … » dans le chat. Gestionnaire admin (ajouter, modifier, valider, refuser). Stockage : sujet mémoire réservé (`scope_workspace:<tenant>`, `scope_agent:<agent>`), donc sans migration | Tester l'extraction automatique avec un vrai modèle |
| **Nom de l'assistant (#35)** | L'accueil du chat lit `display_name` ; sans nom, il affiche « Bonjour, je suis votre assistant… » | Remplacer les ~70 autres mentions visibles de « WeKnora » dans les textes (aide, descriptions) par le nom choisi ou un terme neutre |
| **Médias, avatars, illustrations (#36)** | 394 fichiers de la bibliothèque Metronic de gsms-qualiopi copiés dans `frontend/public/media` : drapeaux, avatars, illustrations claires/sombres, icônes de types de fichiers, bannières, UI. Logos de marques tierces et logos de l'entreprise exclus ; page de connexion et logo non touchés. **Dépôt passé en privé** pour ne pas redistribuer ces fichiers. **Avatar** : Paramètres → Profil utilisateur, à la façon Metronic (photo chargée, recadrée et réduite à 256 px dans le navigateur, ou avatar de la galerie ; `blank.png` par défaut), affiché dans le menu utilisateur et la liste des membres. Route `PUT /auth/me/avatar` (refuse les URL externes et le SVG, 200 Ko max) ; `users.avatar` en TEXT (migration `000137`, SQLite `000054`). **Illustrations** : composant `ThemedIllustration` (variante `-dark` en thème sombre) et option `illustration` d'`EmptyState`, sur l'accueil du chat et les états vides (documents, bases, agents, organisations, artefacts, mémoire partagée). **CI** : 4 Go de mémoire Node pour le job frontend (`vue-tsc` et `vite build` dépassaient 2 Go) | Habiller d'autres pages (pages d'erreur, recherche sans résultat, intégrations) ; les drapeaux ne sont pas encore utilisés (choix de langue, par exemple) |
| **`.env` en anglais (#37)** | Tous les commentaires et titres de section traduits ; seules des lignes de commentaire ont changé | — |
| **Mémoire lot 2 (#33)** | **Projets** créés à la main, avec un agent rattaché dont toutes les conversations alimentent le projet ; fiche Markdown tenue à jour par le modèle, modifiable et régénérable, injectée dans les conversations du projet. **Thèmes automatiques** façon Agent Memory, par personne et pour l'équipe. Migration `000136` (SQLite `000053`) | Choisir le projet depuis l'écran de chat (pour l'instant, le rattachement se fait par l'agent). Tester les fiches et les thèmes avec un vrai modèle |

Méthode retenue avec samir : **expliquer concrètement une fonctionnalité avant de la coder** (la confusion sur Tencent Meeting a coûté des heures), donner des nouvelles à chaque étape, et rendre les fonctions **réglables par espace** plutôt que figées sur une seule façon de faire.

## 3. PR ouvertes

Aucune, sauf celle de ce handoff.

## 4. Environnement local (PC Windows de samir)

Il permet de tester sans toucher au VPS.

- **Go** : Laragon fournit Go 1.26 (`C:\laragon\bin\go\go1.26.0`), mais le backend a besoin de cgo (`pg_query`, duckdb, sqlite-vec), donc il ne compile pas sous Windows. On compile et on teste dans **WSL Ubuntu**, où sont installés Go 1.26 (`/usr/local/go`), `build-essential`, `libsqlite3-dev` et golangci-lint v2.12.2 (`~/bin`).
  - Tests : `CGO_ENABLED=1 go test -tags sqlite_fts5 ./internal/<paquet>/` depuis `/mnt/c/laragon/www/gsms-template`.
  - Lint comme la CI : `~/bin/golangci-lint run --build-tags sqlite_fts5 --new-from-merge-base=$(git merge-base HEAD origin/main) ./internal/...`
  - Ne pas lancer `go build ./...` à la racine : ça parcourt `frontend/node_modules`. Cibler `./cmd/... ./internal/...`.
  - Ne pas lancer `golangci-lint fmt` sur un dossier entier : il reformate des fichiers sans rapport. Cibler les fichiers modifiés.
- **Backend local, aligné sur la prod (depuis le 1er nov.)** : PostgreSQL ParadeDB `v0.25.11-pg17` (pgvector, pg_search) et Redis 7, comme sur le VPS, dans le Docker de WSL.
  - Bases : `docker compose --env-file .env -f docker-compose.dev.yml up -d postgres redis` depuis le dossier du repo dans WSL (conteneurs `WeKnora-postgres-dev` et `WeKnora-redis-dev`, ports 5432 et 6379). Ne pas utiliser `./scripts/dev.sh start` : il démarre aussi docreader et Langfuse.
  - `.env` local à la racine du repo (ignoré par git) : copie de `.env.example` avec des mots de passe générés pour ce PC, `SERVER_PORT=8090` (le 8080 est pris par le nginx de Laragon), `MEETINGS_PUBLIC_URL=http://127.0.0.1:5173` et `LANGFUSE_ENABLED=false`. Il doit être en fins de ligne LF, sinon le backend plante (`strconv.Atoi: "5\r"`).
  - Compilation : `go build -o ~/weknora-pg/WeKnora ./cmd/server`.
  - Lancement : `~/weknora-pg/start.sh` (charge `.env`, remplace les noms des services par `127.0.0.1`, journal dans `~/weknora-pg/server.log`). Le lancer dans une session WSL qui reste ouverte : un `nohup` s'arrête avec la session.
  - Docreader n'est pas lancé : l'import de documents ne fonctionne pas en local tant qu'on ne l'ajoute pas.
- **Ancien backend Lite (SQLite)** : conservé comme sauvegarde, sans être utilisé. Binaire `~/weknora-lite/WeKnora-lite`, `ENV_FILE=~/weknora-lite/.env.lite`, base `~/weknora-lite/data` au niveau de migration 54.
- **Frontend** : Node 24 de Laragon, `npm run dev`, avec `VITE_DEV_PROXY_TARGET=http://<IP de WSL>:8090`. `localhost` ne relaie pas vers WSL sur ce PC ; on obtient l'IP avec `wsl hostname -I`, et elle peut changer au redémarrage de WSL.
- **Compte de test local** : `demo@doculens.ai` / `gsms-local-2026`, recréé dans la base PostgreSQL locale. Aucun modèle d'IA n'y est configuré : il faut en ajouter un dans Paramètres → Gestion des modèles pour voir les fiches, les thèmes et l'extraction tourner.
- **Ne jamais réinitialiser la base locale ni réécrire les réglages de samir sans le prévenir.**
- **Test qui échoue seulement dans WSL** : `TestSkillPythonPackageRecoveryInstallsWithoutPip`, parce que le paquet `python3-venv` manque. Il passe en CI.

## 5. Règles à respecter

- Tout passe par branche + PR. Changements additifs par défaut ; une suppression n'est permise qu'avec l'accord explicite de samir. CodeRabbit relit, son Autofix reste désactivé, et Claude fait les corrections. La CI doit être verte, golangci-lint compris (lignes ≤ 120 caractères, gofumpt, errcheck).
- Déploiement sur le VPS global-it-ss.com : depuis le PC de samir, jamais depuis GitHub Actions. **Aucune nouvelle instance LLM.** On réutilise les 2 LLM de Qualiopi, la même clé OpenRouter, le même utilisateur SMTP et le même compte admin, renseignés uniquement dans le `.env` du VPS, qu'il ne faut jamais écraser. Base de données séparée, projet Compose isolé `globalitss`.
- Ne jamais écrire de secret dans le repo ou la mémoire.
- Données des clients (bases de connaissances, agents, documents, données de chaque appli) : elles ne sont pas dans git mais dans la base et les volumes du VPS. `deploy-vps.sh` les sauvegarde avant chaque mise à jour et s'arrête si la sauvegarde échoue ; une sauvegarde de nuit tourne aussi (chaque semaine, et quand un déclencheur d'appli le demande). Voir [deploy/sauvegardes.md](./deploy/sauvegardes.md).
- Séparation du code (samir, 7 nov.) : le socle GsKnora/gsms-template et chaque appli bâtie dessus restent séparés ; les réglages d'une appli ne vont pas dans les Paramètres du socle.
- Langues : français principal, anglais secondaire. Les autres locales frontend (zh, ja, ko, ru) reçoivent les textes anglais, pour l'audit des clés.
- Les PR empilées (une branche construite sur une autre) sont fusionnées en squash : après chaque fusion, intégrer `main` dans la branche suivante par une fusion normale, sans push forcé, et vérifier qu'aucun bloc n'est dupliqué.

## 6. Priorités pour la suite

1. ~~**Aligner l'instance locale sur la prod**~~ : fait le 1er nov., voir §4 (ParadeDB + Redis dans le Docker de WSL). Reste à ajouter docreader en local si besoin.
2. ~~**Déployer #31 à #37 sur le VPS**~~ : fait dans la nuit du 1er nov., vérifié l'après-midi (voir §1). Prochains déploiements : `VPS_SSH=hostinger ./scripts/deploy-vps.sh` (l'alias `vps` n'existe pas sur le PC de samir).
3. **Tester avec de vrais comptes et un vrai modèle** :
   - une application Teams, Zoom ou Google, avec le guide de l'étape 2 du panneau ;
   - l'extraction automatique vers la mémoire d'équipe ;
   - les fiches de projet et les thèmes.
4. **Mémoire, lot 3** : profil de long terme (persona), par personne et éventuellement par équipe, réglable par espace.
5. **Mémoire, lot 4** : skills appris, proposés à partir des conversations, avec versions, et jamais actifs sans validation humaine.
6. **Interface** : remplacer les autres mentions de « WeKnora » par le nom choisi ; utiliser les médias ailleurs (pages d'erreur, drapeaux pour le choix de langue).
7. **Mémoire, compléments** : choix du projet dans l'écran de chat ; outil de recherche mémoire de l'agent étendu aux portées partagées.
8. **En continu** : réparer ou désactiver le workflow Docker Hub (secrets manquants) ; scan de licences + SBOM en CI ; remplacer le script bootstrap `.env` par un modèle qui réutilise les accès existants.

## 7. Dossier `research/`

Les clones ne sont pas versionnés ; on les récupère avec `./scripts/clone-research.sh`.

| Dépôt | Commit | Usage |
| --- | --- | --- |
| TencentDB Agent Memory | `ecc01a5` | Référence du cœur stratégie A (L2/L3, skills) ; on porte des idées, pas de code (composant UI `tea-component` sans licence) |
| tencentcloud-sdk-go | `779c9a6` | Pas utilisé pour l'instant |
| tencentmeeting-cli | `bd9ab53` | Plus utilisé (ADR 002) |
| tencentcloud-speech-sdk-go | `257f9f5` | Piste ASR/TTS, non prioritaire |
| TIMSDK | `00fb559` | Sans licence : lecture seule ; pas prioritaire |
