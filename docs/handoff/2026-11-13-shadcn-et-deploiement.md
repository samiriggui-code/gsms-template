# Handoff — migration shadcn-vue et déploiements (13 nov. 2026)

À lire par l'agent Claude de VS Code avant de continuer. Rédigé à la fin de la session du 13 nov. sur le ProDesk.

## 1. Où on en est

- **main = `dac48ae`**, et c'est exactement ce qui tourne sur le VPS (`/opt/global-it-ss`, projet Compose `globalitss`), déployé le 13 nov. à 19:43 UTC.
- Sauvegardes prises avant chaque déploiement du jour, dans `/opt/global-it-ss-sauvegardes/` :
  - `2026-11-13T163049Z_avant-mise-a-jour` (#74)
  - `2026-11-13T175547Z_avant-mise-a-jour` (#74 à #77)
  - `2026-11-13T194244Z_avant-mise-a-jour` (#78)
- Vérifié après le dernier déploiement :
  - HTTP 200 sur www.global-it-ss.com, `/docs/`, app.global-it-ss.com et `/login`.
  - Le bundle servi est celui construit depuis `dac48ae`.
  - 177 pages du site (landing + doc FR/EN) et 17 routes de l'app : 0 erreur JS, 0 ressource en échec, 0 lien interne cassé.

### Fusionné le 13 nov.

| PR | Contenu |
| --- | --- |
| #74 | Socle shadcn-vue + Tailwind v4 à côté de TDesign, règle « TDesign à retirer » ([doc](../frontend-shadcn-vue.md)) |
| #75 | Lots 2 et 3 : connexion, inscription, choix de l'espace, coque du back office (barre latérale, en-tête, tiroir mobile, menu du compte, palette ⌘K…) en shadcn-vue ; `vue-sonner` à la place de `MessagePlugin` |
| #76 | Blocs prêts à l'emploi, non branchés : AI Elements Vue (`components/ai-elements/`), ElevenLabs UI Vue (`components/elevenlabs/`, `components/blocks/elevenlabs/`), blocs shadcn-vue (`components/blocks/shadcn/`) ; skill Claude Code `.claude/skills/shadcn-vue/` |
| #77 | Landing réécrite en Vue 3 + Vite + shadcn-vue, pré-rendue (`website-docs/landing/`) ; Next.js (`website-docs/homepage/`) supprimé ; doc VitePress restylée |
| #78 | Back office : libellés de la barre latérale entiers (ancien `max-width: 120px` retiré dans `menu.vue`), en-tête des listes sur mobile dans l'ordre titre → description → boutons, bas du menu aligné |

## 2. Ce qui reste à faire

### 2.1 Migration TDesign → shadcn-vue (priorité)

Ordre prévu dans [frontend-shadcn-vue.md](../frontend-shadcn-vue.md) : les lots 1 à 3 sont faits, il reste :

| Lot | Contenu |
| --- | --- |
| 4 | Pilotage (`components/pilotage/` : coûts, évaluations, retours) |
| 5 | Bases de connaissances et documents |
| 6 | Agents, automatisations, intégrations |
| 7 | Paramètres et administration (la fenêtre Paramètres est encore en TDesign) |
| 8 | Chat et bulle intégrée (`embed`) : s'appuyer sur `components/ai-elements/` (message, sources, inline-citation, reasoning, tool, prompt-input…) |
| 9 | Retrait de TDesign (`tdesign-vue-next`, `tdesign-icons-vue-next`, `tdesign.css`, `tdesign-overrides.less`) |

Au 13 nov. : 197 fichiers `.vue` contiennent encore `<t-…>` (3 248 balises), dont 65 dans `frontend/src/components/` partagés entre écrans. Un composant partagé est migré dans le lot du premier écran qui l'utilise.

**Pilotage (lot 4)** : `views/pilotage/PilotagePage.vue` et `components/pilotage/` (`CostDashboardPanel`, `EvalSuitePanel`, `FeedbackReviewPanel`). Trois onglets : **Coûts et usage**, **Évaluations**, **Retours** (👍/👎 des utilisateurs). Pas de garde-fous dans cette page. Sur un espace neuf, tout est à zéro : prévoir un état vide qui explique quoi faire.

Aujourd'hui, la coque est en shadcn mais le contenu des pages (onglets, filtres, cartes) est encore en TDesign : le mélange se voit, surtout à côté de la nouvelle landing. samir l'a remarqué (« problème avec le layout et les pages backoffice »).

Règles de la migration :
- Chaque fichier migré va dans `src/lib/migratedScreens.test.ts`, qui refuse `<t-…>` et les imports `tdesign`.
- Tout nouveau dossier d'écrans doit être ajouté aux `@source` de `src/assets/theme/shadcn.css`, sinon ses classes Tailwind ne sont pas générées.
- Couleurs par jetons uniquement, icônes Lucide (`@lucide/vue`), textes via `vue-i18n` (français d'abord).
- Vérifier chaque écran à 390 px (iPhone de samir), en police Petite, Normale et Grande.

### 2.2 Questions ouvertes pour samir

- **Nom « Pilotage »** : il n'a pas compris ce que la page pilote. On lui a proposé de la renommer (« Suivi de l'IA », « Qualité & coûts » ou « Tableau de bord IA ») et d'ajouter une phrase d'explication en haut de la page. Il n'a pas encore choisi.
- **Blocs ElevenLabs voice-chat** (`components/blocks/elevenlabs/voice-chat-0x`) : ils parlent à un agent ElevenLabs depuis le navigateur (`VITE_ELEVENLABS_AGENT_ID`). Avant de les brancher, décider comment donner l'accès : agent public, ou URL signée fournie par le backend. Jamais de clé API dans le front.
- Les textes des blocs copiés (#76) sont en anglais et en dur : à passer par `vue-i18n` quand on les branche.

### 2.3 Problèmes connus

- **CI GitHub Actions arrêtée** : tous les jobs sont refusés en 2 s avec « recent account payments have failed or your spending limit needs to be increased ». C'est le cas depuis #74. Les pastilles rouges sur les PR viennent de là, pas de vrais échecs de tests. Tant que ce n'est pas réglé (GitHub → Settings → Billing & plans), les seules vérifications sont celles faites en local.
- **Pas de compte de test en prod** : on n'a pas pu parcourir les pages connectées d'app.global-it-ss.com. On les vérifie sur la copie locale (voir §3.2). Demander un compte à samir si besoin.
- **`vue-tsc` est plus lent** depuis #76 (plus de 600 fichiers copiés) : environ 100 s en incrémental sur le ProDesk, plusieurs minutes sans cache. Penser à lancer les vérifications en arrière-plan.
- `npm install` signale 23 vulnérabilités (`npm audit`), non traitées.
- `website-docs/package-lock.json` pointe vers `mirrors.tencent.com` (403 hors Chine) : pour `npm ci`, réécrire temporairement vers `registry.npmjs.org`, puis remettre le fichier tel quel (ne pas le committer modifié).
- La landing (`website-docs/landing/`) lit encore `NEXT_PUBLIC_APP_URL` / `NEXT_PUBLIC_API_URL` (via `envPrefix`), pour ne toucher ni au `.env` du VPS ni au docker-compose. Ses assets sont sous `/docs/_home/assets`, parce que le routeur amont ne transmet que `/` et `/docs/`.
- Règles mobiles du back office : `frontend/src/assets/theme/platform-viewport-mobile.less` (≤ 768 px, `.platform-route-outlet`).
- Sur le ProDesk, `website-docs/homepage/` subsiste en fichiers non suivis (restes de Next.js). On peut le supprimer.

## 3. Comment travailler

### 3.1 Vérifier le front avant toute PR ou tout déploiement

Depuis `frontend/` :

```bash
npm ci
NODE_OPTIONS=--max-old-space-size=6144 npx vue-tsc --build
npm test                      # 2368 réussis, 0 échec, 1 ignoré au 13 nov.
NODE_OPTIONS=--max-old-space-size=6144 npx vite build
```

Pour le site, depuis `website-docs/` : `npm ci && npm --prefix landing ci`, puis `WEKNORA_SKIP_SITE_LINK_CHECK=1 npm run build`.

### 3.2 Back office local, connecté, sur le ProDesk

C'est ce qui a servi à vérifier #78. Il était encore en marche à la fin de la session :
- Base et Redis : conteneurs existants `gsms-essai-pg` (port 55432, base `gsmsknora`, utilisateur `gsms`) et `gsms-essai-redis` (port 56379). Les mots de passe sont dans la config des conteneurs (`docker inspect`), pas dans le dépôt.
- Backend : `docker run -d --name gsms-local-app --network host --env-file <fichier> gsms-weknora-app:latest`. Le fichier part du `.env` local, avec `DB_HOST=127.0.0.1`, `DB_PORT=55432`, `DB_USER=gsms`, `DB_NAME=gsmsknora`, `REDIS_ADDR=127.0.0.1:56379`, les mots de passe ci-dessus, `SERVER_PORT=8090` et `LANGFUSE_ENABLED=false`. Santé : `curl http://127.0.0.1:8090/health`.
- Front : depuis `frontend/`, `VITE_DEV_PROXY_TARGET=http://127.0.0.1:8090 npx vite --port 5199`.
- Compte de test local : `claude-test@local.test` / `Gsms-local-2026!` (base locale uniquement).
- L'image `gsms-weknora-app:latest` est celle du dernier déploiement. Après un changement du backend, la reconstruire (`docker compose build app`) ou relancer `deploy-vps.sh`.
- Pour arrêter : `docker rm -f gsms-local-app`, `docker stop gsms-essai-pg gsms-essai-redis`, puis arrêter Vite.

### 3.3 Déployer sur le VPS

Depuis la racine du dépôt sur le ProDesk, sur `main` à jour (`git fetch origin && git merge --ff-only origin/main`) :

```bash
./scripts/deploy-vps.sh
```

- Les images (site, frontend, app, docreader) sont construites sur le ProDesk et envoyées au VPS par `docker save | ssh vps docker load`. Le VPS ne compile rien. **Ne jamais utiliser `--build-sur-vps`.**
- Le script refuse de partir si le dépôt local n'est pas exactement sur `origin/main` ou si un fichier suivi est modifié.
- Il sauvegarde les données avant la mise à jour et s'arrête si la sauvegarde échoue.
- Compter 7 à 9 minutes. Le lancer détaché (`setsid nohup … &`) : une commande coupée par un délai pendant la mise à jour laisserait le VPS à moitié à jour.
- **Ne jamais toucher au `.env` du VPS. Aucune nouvelle instance LLM.**
- Après : vérifier HTTP 200 sur www, `/docs/`, app et `/login`, et `docker compose -p globalitss ps` sur le VPS (`ssh vps`).

## 4. Règles (rappel)

- Tout passe par une branche + une PR. Pas de worktree ni de dossier-copie dans `~/Projects` : on crée la branche dans le dépôt existant.
- Changements additifs par défaut ; une suppression seulement avec l'accord explicite de samir.
- PR empilées fusionnées en squash ; ensuite, intégrer `main` dans la branche suivante par une fusion normale, sans push forcé.
- Aucun secret dans le dépôt ni dans la mémoire.
- Français d'abord, anglais ensuite (les locales zh, ja, ko et ru reçoivent les textes anglais).
