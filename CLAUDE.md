# Instructions pour Claude (gsms-template)

Avant toute tâche, lire **[HANDOFF.md](./HANDOFF.md)** : état du projet GsKnora, travail déjà fait, PR ouvertes, dossier `research/` et règles à respecter (déploiement VPS, secrets, licences).

Règles clés :

- Tout passe par branche + PR. Changements additifs par défaut ; une suppression n'est permise qu'avec l'accord explicite de samir.
- Déploiement sur global-it-ss.com : ne lancer **aucune** nouvelle instance LLM. Réutiliser les LLM, la clé OpenRouter, le SMTP et le compte admin déjà en place pour Qualiopi, renseignés seulement dans le `.env` du VPS. Ne jamais écraser le `.env` existant.
- Ne jamais écrire de secret dans le repo.
- Langues : français principal, anglais secondaire.
- Dossier `research/` : lancer `./scripts/clone-research.sh` seulement si `research/` est vide.
- Déploiement : depuis le PC de samir (`./scripts/deploy-vps.sh`), pas depuis GitHub Actions.
- On ne compile jamais sur le VPS : `deploy-vps.sh` construit les images sur le PC et les envoie au VPS (voir [docs/deploy-vps.md](./docs/deploy-vps.md)). Ne pas lancer `deploy-global-it-ss.sh` sans `--images-pretes` sur le VPS.
- Front : **shadcn-vue partout, TDesign à retirer** (décision du 13 nov. 2026). Aucun nouveau composant `<t-…>` ; tout écran touché est migré vers `frontend/src/components/ui/` (Tailwind v4, icônes Lucide, couleurs par jetons). Voir [docs/frontend-shadcn-vue.md](./docs/frontend-shadcn-vue.md).
