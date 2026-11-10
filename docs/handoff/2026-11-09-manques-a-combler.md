# Handoff : brancher GsKnora sur des apps et combler les manques (9 nov. 2026)

À lire avec [HANDOFF.md](../../HANDOFF.md), dont les règles restent valables : branche + PR, aucune suppression sans l'accord de samir, aucun secret dans le dépôt, français d'abord.

**Reprendre ici :** branche `feat/chantier-manques-template`. Rien de ce chantier n'a commencé dans le code : la section 3 décrit le travail à faire.

## 1. Objectif

GsKnora est le moteur IA (RAG, agents, chat, mémoire, voix) de plusieurs apps, sans réécrire ces apps en Go ou en Vue. Une seule instance, **un espace par app cliente**. L'app appelle GsKnora et garde son langage et ses écrans.

Deux diagrammes, à ouvrir dans un navigateur :

- [gsknora-audit.html](./gsknora-audit.html) : l'audit des réglages et des branchements (source : `gsknora-audit.candidate.json`) ;
- [gsknora-manques.html](./gsknora-manques.html) : le même, avec les manques en couleur (source : `gsknora-manques.candidate.json`).

Recette pour une nouvelle app :

1. Créer son espace : `POST /api/v1/tenants`, avec une clé plateforme.
2. Y configurer ses modèles et ses bases.
3. Créer un agent par usage.
4. Lui donner une clé API limitée à ses bases (`retrieve`, `chat`, `ingest`, avec expiration).
5. Brancher son backend (`POST /sessions`, puis `POST /agent-chat/:id` en SSE), le widget en mode sécurisé, puis ses outils exposés en MCP.

Identité des utilisateurs de l'app : `X-External-User-Token` (JWT HS256 : `aud=weknora`, `sub`, `tenant_id`, `exp` de 24 h au plus), à régler dans Paramètres → API.

## 2. État au 9 nov.

**Dans `main` (`469d6d8de`) :** Docling et Mistral OCR (#50, qui contient aussi #45), images construites depuis le dépôt (#29), infos de build (#30).

**Sur cette branche, non mergé :**

| Commit | Contenu | À savoir |
| --- | --- | --- |
| Encadré d'accès de dev | `Login.vue` affiche le compte de dev, uniquement en mode dev | Lit `frontend/.env.development.local` (ignoré par Git) |
| Port de la doc | `VITEPRESS_DEV_PORT` dans `website-docs/scripts/dev-site.mjs` | Évite le conflit avec l'app sur 5173 |
| Prompts en français | Prompts des agents traduits, mention Tencent retirée, identité « Jarvis » | **Ne pas merger tel quel, voir ci-dessous** |

**Décision à prendre sur les prompts.** « Jarvis » est le nom de l'instance de samir, pas du socle. Les prompts de `config/prompt_templates/` portent maintenant ce nom. Avant de merger dans `main`, remettre un nom neutre (`GsKnora`) ou rendre le nom configurable. La traduction et le retrait de la mention Tencent peuvent, eux, rejoindre le socle. Les prompts d'intention, de repli, de système et de l'assistant intégré restent en anglais, à part leur identité.

**Vérifié :** connexion, 4 agents répondant via Claude Sonnet 5.5, synthèse vocale ElevenLabs avec la voix Jarvis, SearXNG, DuckDuckGo et Keenable (test de connexion), go vet, lint et tests du frontend sur #50.

**Non vérifié :**

- Docling et Mistral OCR n'ont été testés que contre de faux serveurs.
- Aucun parcours complet app → GsKnora n'a été exécuté.
- L'orbe vocale n'a pas été testée à l'écran.
- Une réponse d'agent utilisant réellement la recherche web non plus.

**Problèmes ouverts :**

- **La CI GitHub ne tourne plus** : facturation du compte (*Billing & plans*). #50 a été mergée sur vérifications locales.
- **4 tests SQLite échouent** avec le tag `sqlite_fts5` dans `internal/database` : ils attendent la migration 54 alors que `main` en est à 55. Antérieur à #50.
- **PR #45** : à fermer, #50 contient ses changements.
- **PR #43, #44, #46, #47** : encore ouvertes.
- **VPS en retard** : `473bd9d81` (#38). Déploiement : voir `HANDOFF.md`.

## 3. Chantier : les manques à combler

Ordre conseillé : PR 1 (points 1 et 2), PR 2 (point 3), puis le reste.

### 1. Masquer l'extension Chrome

Dans `frontend/src/config/hiddenFeatures.ts` : `HIDDEN_INTEGRATIONS = new Set(['claw', 'chrome'])`. Ajuster `settingsRoute.test.ts`. Raison : l'extension n'est pas dans ce dépôt, n'est pas à la marque, et son éditeur n'a pas été vérifié.

### 2. Droit « voix » pour les clés API

Aujourd'hui, `internal/router/routes_voice.go:15` exige l'accès complet. Droit dédié, car la voix coûte de l'argent chez ElevenLabs :

- `internal/types/tenant_api_key.go` : `APIKeyCapabilityVoice APIKeyCapability = "voice"`, et son `case` dans la validation (vers la ligne 173) ;
- `internal/router/rbac.go` : `apiKeyVoice(base)`, sur le modèle de `apiKeyChat` ;
- `routes_voice.go` : `apiKeyVoice(apiKeyFullAccess())` ;
- `frontend/src/api/tenant/index.ts` (union, ligne 71) et `ApiIntegrationSettings.vue` (libellé, ligne 870) ;
- textes dans les 7 langues (`capabilityVoice`, `capabilityVoiceHint`), audit i18n compris ;
- un cas dans `internal/router/router_api_key_capabilities_test.go`.

À vérifier en codant : que `internal/handler/voice*` fonctionne avec une clé API (identité sans utilisateur réel).

### 3. Prouver le parcours complet

Créer `scripts/test-app-integration.sh`, avec une vraie instance :

1. créer une base et une clé limitée (`retrieve`, `chat`, `ingest`) ;
2. importer un document (`POST /knowledge-bases/:id/knowledge/file`) et attendre la fin de l'analyse ;
3. ouvrir une session, poser une question sur le document ;
4. vérifier que la réponse cite la source ;
5. vérifier qu'une clé limitée à une autre base reçoit 403 ;
6. vérifier que deux `X-External-User-ID` ont des conversations séparées.

### 4. Client par langage

Pas de SDK complet (seul un SDK Go existe, dans `client/`). Un petit client pour la première vraie app, dans son langage : `createSession`, `ask` (lecture SSE), `uploadDocument`. Si une app a besoin de toute l'API, générer le client depuis `docs/swagger.json`.

### 5. Automatisations par API : ne pas faire

C'est volontaire : `internal/router/routes_automation.go` et `internal/application/service/automation.go:168` refusent les identités synthétiques, car une automatisation s'exécute au nom d'une personne. L'app garde son planificateur et appelle `/sessions` puis `/agent-chat`. Ce manque peut être retiré du diagramme.

### 6. Tester Docling et Mistral OCR

Pas de code à écrire. Docling : `COMPOSE_PROFILES=docling`, endpoint `http://docling:5001`. Mistral : clé dans Paramètres → Moteurs d'analyse. L'image Docling n'embarque Tesseract qu'en anglais : on utilise son OCR local par défaut.

## 4. Remonter un environnement de dev

Ce qui n'est **pas** dans Git : `.env`, la base de dev, `frontend/.env.development.local`, les clés. Ils restent sur la machine d'origine (ProDesk).

Sur le portable :

1. `git fetch && git switch feat/chantier-manques-template`.
2. Créer `.env` depuis `.env.example`, avec des secrets générés. Sous WSL, suivre la section 4 de `HANDOFF.md`.
3. **Ne pas réutiliser une base d'un autre projet.** Sur la ProDesk, les conteneurs `WeKnora-*-dev` appartiennent à `gsms-qualiopi-go`. Le template y a ses propres conteneurs `gsknora-dev-*` (Postgres 5433, Redis 6380, SearXNG 8888).
4. Le serveur doit autoriser SearXNG local : `SSRF_WHITELIST=127.0.0.1`.
5. Pour la landing et la doc en même temps que l'app : `VITEPRESS_DEV_PORT=5174 HOMEPAGE_DEV_PORT=3000 NEXT_PUBLIC_APP_URL=http://127.0.0.1:5173 npm --prefix website-docs run dev`.

Réglages à refaire dans l'app sur une base neuve :

| Usage | Modèle |
| --- | --- |
| Chat | Claude Sonnet 5.5 (Anthropic) |
| Reranker | `jina-reranker-v3.5` |
| Embeddings | `jina-embeddings-v3` ou `bge-m3` (Ollama) |
| Dictée | ElevenLabs `scribe_v1` |
| Voix | ElevenLabs `eleven_flash_v2_5`, voix Jarvis `HhLkLX9WkAwlzDXzuHzd` |
| Recherche web | SearXNG par défaut |

Les 4 agents utilisent Claude, le reranker Jina et Scribe. Le prompt de « Réponse rapide » était enregistré dans la base : son texte est dans [prompt-reponse-rapide.fr.md](./prompt-reponse-rapide.fr.md), à coller dans l'agent. Les clés sont à ressaisir dans l'app.

## 5. Consignes de travail avec samir

- Expliquer concrètement une fonctionnalité avant de la coder, en français simple.
- Vérifier le code avant d'affirmer. Dire ce qui n'a pas été testé.
- Ne pas merger, déployer ni supprimer sans demande explicite.
- Le VPS est un serveur de test, mais il héberge de nombreux autres projets : ne toucher qu'à `globalitss`.
