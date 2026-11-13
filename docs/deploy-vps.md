# Déploiement VPS (Global-IT-SS)

Production sur **`/opt/global-it-ss`** (`samiriggui-code/gsms-template`), projet Docker **`globalitss`**, réseau Traefik **`gsms`**.

## Surfaces publiques

| URL | Contenu | Service Compose |
|-----|---------|-----------------|
| `www.global-it-ss.com` / apex | **Homepage unifiée** + **`/docs/`** (FR/EN) | **`site`** → image `gsms-site` (build `website-docs/`) |
| `app.global-it-ss.com` | Back-office WeKnora | **`frontend`** → `gsms-weknora-ui` |

L’ancien dossier **`landing/`** et le conteneur **`landing`** ne sont plus utilisés.

## Mise à jour (VPS ou depuis ta machine)

```bash
cd /opt/global-it-ss
cp -a .env ".env.bak.$(date -u +%Y%m%dT%H%M%SZ)"
git fetch origin
git checkout main
git pull --ff-only
unset COMPOSE_PROJECT_NAME
chmod +x ./scripts/deploy-global-it-ss.sh
./scripts/deploy-global-it-ss.sh
```

Rebuild complet (site + UI) :

```bash
./scripts/deploy-global-it-ss.sh --no-cache
```

Wrapper local : `./scripts/deploy-vps.sh` (SSH alias `vps`, branche `main` par défaut, `GIT_REF=…` pour une autre).

**On ne compile pas sur le VPS.** Par défaut, `deploy-vps.sh` construit les quatre images (site, frontend, app,
docreader) sur le PC, sur le commit exact de `origin/<GIT_REF>`, avec les réglages de build lus dans le `.env` du
VPS (liste fermée, aucune clé secrète). Il envoie ensuite au VPS les seules images qui ont changé
(`docker save | ssh | docker load`). Le VPS récupère le code, sauvegarde les données et redémarre avec
`deploy-global-it-ss.sh --images-pretes`, c'est-à-dire `up -d --no-build`. Conditions : le dépôt local est
propre et sur `origin/<GIT_REF>`, et le PC a la même architecture que le VPS (le script le vérifie).
`--build-sur-vps` garde l'ancien mode, à éviter : la compilation charge le serveur de production.

## Fichiers Compose

Trois fichiers fusionnés :

1. `docker-compose.yml` — services `site`, `frontend`, `app`, …
2. `deploy/docker-compose.traefik.yml` — routeurs `gsms-site` / `gsms-app`
3. `deploy/docker-compose.traefik.gsms.yml` — réseau `gsms`, pas de port hôte sur `app`

Détails : `deploy/deploy-global-it-ss-vps.md`.

## Vérifications

```bash
docker ps --filter name=globalitss --format 'table {{.Names}}\t{{.Image}}\t{{.Status}}'
curl -sI https://www.global-it-ss.com/ | head -5
curl -sI https://www.global-it-ss.com/docs/ | head -5
curl -sI https://app.global-it-ss.com/ | head -5
```
