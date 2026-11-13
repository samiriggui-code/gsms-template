# Handoff — GsKnora (2 nov. 2026)

> **À lire en premier (13 nov. 2026, soir) :** suite de la migration du front vers shadcn-vue, état de `main` et du VPS, prochain lot (Pilotage) : [docs/handoff/2026-11-13-suite-shadcn-vue.md](docs/handoff/2026-11-13-suite-shadcn-vue.md).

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
  - **#39 — Handoff** : instance locale alignée sur la prod, état du déploiement, clé AES du VPS.
  - **#40 — Voix** : type de modèle **TTS**, fournisseur **ElevenLabs** (TTS + transcription), dictée (micro) et lecture à voix haute dans le chat, réglages par espace (Valeurs par défaut → Voix dans le chat). Doc `website-docs/03-features/30-voice.md`.
  - **#41** : entrée « GitHub » retirée du menu utilisateur.
  - **#42** : **WeKnora Cloud masqué** de l'interface (menu, fournisseur de modèles, moteur d'analyse) ; code serveur conservé. Mécanisme commun : `frontend/src/config/hiddenFeatures.ts`.
- **Déployé :** **#39 à #42 ne sont pas encore déployés** (voix, masquages). Le VPS (`/opt/global-it-ss`, projet Compose `globalitss`) tourne sur `473bd9d81`, donc **avec #31 à #37** : images reconstruites le 1er nov. vers 02:25 (heure de Paris), base migrée de 134 à 137, sauvegarde préalable dans `backups/globalitss-20261101T012131Z.sql.gz`. Vérifié le 1er nov. après-midi : www, /docs/ et app.global-it-ss.com répondent 200, médias servis, aucune erreur fatale dans les journaux. `SYSTEM_AES_KEY` : la clé du VPS faisait 64 caractères (générée avec `openssl rand -hex 32`), donc le backend l'ignorait et ne chiffrait rien. La base ne contenait aucune valeur chiffrée ni aucun modèle. Le 1er nov., la seule ligne `SYSTEM_AES_KEY` a été remplacée par une clé de 32 caractères (`openssl rand -hex 16`), après une copie dans `.env.bak.20261101T131707Z`, puis le conteneur `app` a été recréé. **Cette clé ne doit plus changer** : la perdre rend irrécupérables les secrets chiffrés avec elle.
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

### Travail du 1er au 2 nov. (avec Claude)

| Sujet | Ce qui a été fait | Reste à faire |
| --- | --- | --- |
| **Voix (#40, fusionnée)** | Type de modèle TTS dans tout le catalogue ; protocoles OpenAI `/audio/speech` (OpenAI et serveurs compatibles) et ElevenLabs (TTS, transcription `scribe_v1`, `xi-api-key`) ; champ « voix par défaut » des modèles TTS ; test de connexion TTS. Chat : bouton micro, bouton « Lire à voix haute » (chat et agents), lecture automatique des seules réponses vues en direct, Markdown nettoyé avant lecture ; erreurs des fournisseurs traduites en français (crédit épuisé, clé refusée…) sans renvoyer leur réponse brute | **Tester avec un vrai compte** : ElevenLabs a une facture impayée, OpenRouter n'a plus de crédit (voir §4) |
| **Tencent pour la voix** | Analyse de `research/tencentcloud-speech-sdk-go` : **non branché** (service chinois, risque RGPD, peu d'apport) ; on reprend ses idées avec les fournisseurs existants | Dictée en direct (flux), plus tard |
| **Séparation des intervenants (#43, ouverte)** | ElevenLabs Scribe avec `diarize=true` ; transcription d'un audio importé ou joint au chat : `[01:23] Intervenant 2 : …` | Fusionner après CI |
| **Mémoire lot 3 (#44, ouverte)** | Profil long terme de chaque personne (4 couches, 2 000 caractères) et charte de l'équipe (1 200), repris d'Agent Memory (couche 3) ; contrôle « JEV » avant réécriture ; texte modifié à la main conservé ; injectés en tête de chaque conversation ; migration 138 / SQLite 55 | Fusionner après CI ; tester avec un vrai modèle |
| **Masquages (#45, ouverte)** | MinerU Cloud et PaddleOCR-VL Cloud (API en Chine) retirés des écrans de choix du moteur d'analyse ; Claw Skill (compétence OpenClaw tierce) retirée du menu des intégrations | Fusionner après CI |
| **CLI (#46, ouverte)** | L'image du serveur compile la CLI pour Windows, macOS et Linux ; routes publiques `/api/v1/cli/downloads` et `/api/v1/cli/download?platform=…` ; la page CLI propose le téléchargement et la commande d'installation au lieu du dépôt Tencent | **Le test Go `internal/handler/cli_download_test.go` n'a pas été lancé en local** (arrêt du travail sur le PC) : vérifier la CI ; la compilation Linux de la CLI non plus (cache WSL abîmé, réparé depuis) |
| **Moteurs d'analyse** | anydoc est **actif en prod** (le binaire du VPS l'inclut) ; inactif en local seulement (il faut Rust, abandonné faute de place sur C:) | Optionnel : MinerU ou PaddleOCR-VL auto-hébergés en conteneur sur le VPS pour les PDF complexes ou les scans |

Décisions de samir pendant ces deux jours : pas de service chinois (Tencent, MinerU Cloud, PaddleOCR-VL Cloud, WeKnora Cloud) ; on masque plutôt qu'on supprime, pour garder des mises à jour sans conflit depuis WeKnora d'origine ; toujours répondre **en français**.

## 3. PR ouvertes

- **#43** — séparation des intervenants (ElevenLabs Scribe), avec la correction demandée par CodeRabbit (heure de chaque ligne).
- **#44** — mémoire lot 3 : profil long terme et charte d'équipe.
- **#45** — masquage de MinerU Cloud, PaddleOCR-VL Cloud et Claw Skill.
- **#46** — CLI compilée par le serveur et proposée au téléchargement.
- La PR de ce handoff.

Pour chacune : attendre la CI verte et la revue CodeRabbit, corriger si besoin, fusionner en squash. #43 à #46 partent toutes de `main` et touchent des fichiers différents, sauf les fichiers de traduction (`frontend/src/i18n/locales/*.ts`) pour #44 et #46 : en cas de conflit, intégrer `main` par une fusion normale.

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
- **Compte de test local** : `demo@doculens.ai` / `gsms-local-2026`, recréé dans la base PostgreSQL locale. Aucun modèle de chat n'y est configuré.
- **Modèles de voix locaux** (base PostgreSQL locale seulement, clés chiffrées, jamais dans le dépôt) : « ElevenLabs Jarvis » (TTS `eleven_v4_turbo`, voix `HhLkLX9WkAwlzDXzuHzd`), « ElevenLabs Scribe » (ASR `scribe_v1`) et « Whisper (OpenRouter) » (ASR `openai/whisper-large-v3`, avec la clé OpenRouter de Qualiopi, déchiffrée de sa base). Les deux comptes refusent les appels : **facture ElevenLabs impayée**, **crédit OpenRouter épuisé**. La clé OpenRouter de `/opt/gsms/.env` et `/opt/jarvis-demo/.env` est périmée (« User not found »).
- **`.env` local** : contient aussi `SSRF_WHITELIST=127.0.0.1`, ajouté pour tester avec un faux serveur de voix local ; à retirer si on n'en a plus besoin.
- **Disque C: du PC Windows** : il s'est rempli deux fois (WSL grossit avec les caches Go). Le 2 nov., 12,5 Go de caches vidés dans WSL (`go clean -cache`, `docker builder prune`). Le mode « disque creux » de WSL est refusé par Microsoft (risque de corruption) : ne pas le forcer.
- **Arrêt du 2 nov.** : le travail sur gsms-template s'arrête sur ce PC, réservé désormais au dépôt `gsms-qualiopi-go`. Backend local, Vite et conteneurs `WeKnora-postgres-dev` / `WeKnora-redis-dev` arrêtés (`docker compose stop`, volumes et données conservés). Reprise prévue sur la machine Omarchy : cloner le dépôt, `./scripts/clone-research.sh`, recréer un `.env` local à partir de `.env.example` (aucune base locale à reprendre : la base de ce PC reste ici).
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
3. **Fusionner #43 à #46**, puis **déployer #39 à #46 sur le VPS** (`VPS_SSH=hostinger ./scripts/deploy-vps.sh`) : migrations 138 appliquées automatiquement ; vérifier la page CLI (téléchargements) et la voix.
3 bis. **Tester avec de vrais comptes et un vrai modèle** (régler la facture ElevenLabs ou recharger OpenRouter pour la voix) :
   - une application Teams, Zoom ou Google, avec le guide de l'étape 2 du panneau ;
   - l'extraction automatique vers la mémoire d'équipe ;
   - les fiches de projet et les thèmes.
4. ~~**Mémoire, lot 3**~~ : fait (#44, à fusionner).
5. **Mémoire, lot 4** : skills appris, proposés à partir des conversations, avec versions, et jamais actifs sans validation humaine.
6. **Interface** : remplacer les autres mentions de « WeKnora » par le nom choisi ; utiliser les médias ailleurs (pages d'erreur, drapeaux pour le choix de langue).
7. **Mémoire, compléments** : choix du projet dans l'écran de chat ; outil de recherche mémoire de l'agent étendu aux portées partagées.
8. **Documentation** : la page anglaise `website-docs/en/05-clients/02-cli.md` est encore en chinois au-delà de l'introduction (héritage WeKnora).
9. **Ensuite (demande de samir)** : un mécanisme pour accueillir n'importe quel noyau métier Python dans WeKnora, sur le modèle de gsms-qualiopi (serveur MCP du noyau, déclaration automatique, en-tête `X-WeKnora-Principal` pour l'identité de la personne, comptes WeKnora par personne). À expliquer et valider avec samir avant de coder.
10. **En continu** : réparer ou désactiver le workflow Docker Hub (secrets manquants) ; scan de licences + SBOM en CI ; remplacer le script bootstrap `.env` par un modèle qui réutilise les accès existants.

## 7. Dossier `research/`

Les clones ne sont pas versionnés ; on les récupère avec `./scripts/clone-research.sh`.

| Dépôt | Commit | Usage |
| --- | --- | --- |
| TencentDB Agent Memory | `ecc01a5` | Référence du cœur stratégie A (L2/L3, skills) ; on porte des idées, pas de code (composant UI `tea-component` sans licence) |
| tencentcloud-sdk-go | `779c9a6` | Pas utilisé pour l'instant |
| tencentmeeting-cli | `bd9ab53` | Plus utilisé (ADR 002) |
| tencentcloud-speech-sdk-go | `257f9f5` | Analysé le 2 nov. : non branché (service chinois) ; idée reprise : séparation des intervenants (#43) |
| TIMSDK | `00fb559` | Sans licence : lecture seule ; pas prioritaire |
