# Handoff du 13 nov. 2026 (soir) : suite de la migration du front vers shadcn-vue

Ce document sert à l'agent Claude de VS Code qui reprend le travail en local sur le PC de samir. Lire aussi [CLAUDE.md](../../CLAUDE.md) et [docs/frontend-shadcn-vue.md](../frontend-shadcn-vue.md), qui fixe la règle et la méthode.

## 1. État au 13 nov. 2026, 20 h 45 (Paris)

**`main` = `dac48ae`, déployé sur le VPS global-it-ss.com** (www, /docs et l'app répondent en 200, sans erreur JS). Une sauvegarde a été faite avant : `/opt/global-it-ss-sauvegardes/2026-11-13T194244Z_avant-mise-a-jour`.

| PR | Contenu | État |
| --- | --- | --- |
| #74 | Lot 1 : socle shadcn-vue (68 composants dans `frontend/src/components/ui`, Tailwind v4 sans preflight, jetons, règle « TDesign à retirer ») | Fusionnée, déployée |
| #75 | Lots 2 et 3 : connexion, inscription, choix de l'espace, coque du back office (barre latérale, en-tête, tiroir mobile, menu du compte, palette ⌘K…), outils communs (`AppIcon`, `confirmDialog`, `GsTooltip`, `toast`) | Fusionnée, déployée |
| #76 | Blocs prêts à l'emploi : AI Elements Vue, ElevenLabs UI Vue, blocs shadcn-vue, skill `.claude/skills/shadcn-vue` (rien n'est encore branché sur un écran) | Fusionnée, déployée |
| #77 | Landing publique refaite en **Vue 3 + Vite + shadcn-vue**, pré-rendue (`website-docs/landing/`), `/docs/models` inclus, Next.js (`website-docs/homepage/`) supprimé, doc VitePress restylée | Fusionnée, déployée |
| #78 | Corrections du back office : libellés entiers dans la barre latérale (plus de `max-width: 120px`), en-tête des listes sur iPhone dans l'ordre titre → description → boutons | Fusionnée, déployée |

**Ce qui n'a pas été vérifié :** l'app connectée en prod (pas de compte de test prod ; vérifié sur une copie locale), et Safari (tests faits sous Chromium seulement). samir teste chaque PR sur son iPhone.

## 2. Ce qui reste à faire, dans l'ordre

samir a choisi **un lot à la fois**, une branche et une PR par lot, sans agents en parallèle.

| Lot | Contenu | Fichiers TDesign restants (approx.) |
| --- | --- | --- |
| **4 (prochain)** | **Pilotage** : `views/pilotage/PilotagePage.vue` + `components/pilotage/` (`CostDashboardPanel`, `EvalSuitePanel`, `FeedbackReviewPanel`) | 4 |
| 5 | Bases de connaissances et documents (`views/knowledge/`, composants liés) | ~40 |
| 6 | Agents, automatisations, intégrations (`views/agent`, `automation`, `integrations`, `espace-ia`, `toolbox`) | ~20 |
| 7 | Paramètres et administration (`views/settings`, `organization`, `system`) | ~42 |
| 8 | Chat et bulle intégrée (`views/chat`, `conversations`, `creatChat`, `embed`, `artifacts`) : réutiliser `components/ai-elements/` et `components/elevenlabs/` (#76) | ~28 |
| 9 | Retrait de TDesign : `tdesign-vue-next`, `tdesign-icons-vue-next`, `tdesign.css`, `tdesign-overrides.less`, puis remplacer les renvois de jetons dans `shadcn.css` par des valeurs directes (accord de suppression donné par samir le 13 nov.) | — |

Au 13 nov. : 197 fichiers `.vue` contiennent encore `<t-…>` (3 248 balises), dont 65 dans `frontend/src/components/` partagés entre écrans. Migrer un composant partagé dans le lot du premier écran qui l'utilise.

**Pilotage, à savoir :** trois onglets, **Coûts et usage**, **Évaluations**, **Retours** (👍/👎 des utilisateurs). Pas de garde-fous dans cette page, contrairement à ce que dit le tableau de `docs/frontend-shadcn-vue.md`. samir n'a pas compris le nom « Pilotage » : il lui a été proposé de le renommer (« Tableau de bord IA » ou « Qualité & coûts ») et d'ajouter une phrase d'explication en haut de la page. **Lui demander son choix avant de renommer.** Sur un espace neuf, tout est à zéro : prévoir un état vide qui explique quoi faire.

## 3. Méthode pour chaque lot

1. Partir de `main` à jour, nouvelle branche, une PR par lot.
2. Racine de chaque écran migré : `class="gs-ui"`. Ajouter tout nouveau dossier migré dans les `@source` de `frontend/src/assets/theme/shadcn.css`, sinon les classes Tailwind ne sortent pas.
3. Composants `@/components/ui/…`, icônes Lucide (`@lucide/vue`), couleurs par jetons seulement, textes par `vue-i18n` (français, puis anglais ; les autres locales reçoivent l'anglais).
4. Remplacements : `MessagePlugin` → `toast` (`vue-sonner`), `DialogPlugin.confirm` / `t-popconfirm` → `confirmDialog` (`lib/confirm.ts`), `t-tooltip` → `GsTooltip`, `t-tag` → `Badge` + `tagVariant`, `t-icon` → `AppIcon` (noms qui sont des données) ou import Lucide direct.
5. Ajouter chaque fichier migré à `frontend/src/lib/migratedScreens.test.ts` (échoue s'il reste `<t-` ou un import `tdesign`).
6. Vérifier à 1440 px et à 390 px (iPhone, police Petite, Normale, Grande), clair et sombre. Les règles mobiles du back office sont dans `frontend/src/assets/theme/platform-viewport-mobile.less` (≤ 768 px, `.platform-route-outlet`).
7. Tests en local avant la PR (la CI GitHub et CodeRabbit ne sont pas obligatoires : GitHub Actions est bloqué par la facturation, les jobs ne démarrent pas) :
   ```bash
   cd frontend
   npm test                                              # node:test via tsx
   NODE_OPTIONS=--max-old-space-size=6144 npx vue-tsc --noEmit
   NODE_OPTIONS=--max-old-space-size=6144 npm run build
   ```
8. Mettre des captures avant / après (desktop et mobile) dans la PR.

## 4. Déploiement

- Uniquement sur demande explicite de samir, depuis son PC ou le ProDesk : `./scripts/deploy-vps.sh` construit les images en local et les envoie au VPS. **On ne compile jamais sur le VPS.** Ne jamais écraser le `.env` du VPS, ne lancer aucune nouvelle instance LLM, ne jamais écrire de secret dans le dépôt. Voir [docs/deploy-vps.md](../deploy-vps.md).
- Une seule instance GsKnora sur ce VPS (global-it-ss) ; le contrôle des liens du site est désactivé là-bas (`WEKNORA_SKIP_SITE_LINK_CHECK=1`) à cause de pages anglaises manquantes, problème antérieur.

## 5. Pièges connus

- `website-docs/package-lock.json` pointe vers `mirrors.tencent.com` (403 hors Chine) : pour `npm ci`, réécrire temporairement vers `registry.npmjs.org`, puis remettre le fichier tel quel (ne pas le committer modifié).
- La landing (`website-docs/landing/`) lit encore `NEXT_PUBLIC_APP_URL` / `NEXT_PUBLIC_API_URL` (via `envPrefix`) pour ne pas toucher au `.env` du VPS ni au docker-compose. Ses assets sont sous `/docs/_home/assets`, parce que le routeur amont ne transmet que `/` et `/docs/`.
- Ne pas committer `website-docs/homepage/` (supprimé) ni `next-env.d.ts`.
- `docs/frontend-shadcn-vue.md` dit encore que la landing est dans `website-docs/homepage/` en Next.js : c'est faux depuis #77, à corriger au passage.
- Sur le ProDesk, la session distante a laissé tourner un back office de test local (backend `gsms-local-app` sur le port 8090, Vite sur 5199, base `gsms-essai`). L'arrêter si samir n'en a plus besoin.

## 6. Autres chantiers en attente (hors front)

- Reconstruction de gsms-platform sur le socle allégé : choix de samir en attente (branche dans gsms-platform ou nouveau dépôt).
- Lot « compilation GitHub Actions + GHCR » : bloqué tant que la facturation Actions n'est pas réglée.
- Garde-fous en mode « journaliser seulement » : à tester avant de passer en « bloquer ».
- Docreader partagé : réseau par instance, plus tard.
