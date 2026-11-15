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

## Docreader partagé

Le docreader ne garde rien entre deux requêtes : les images extraites reviennent dans la réponse gRPC. Un seul
docreader peut donc servir toutes les instances GsKnora d'une machine, au lieu d'un par instance.

1. Une fois par machine : copier `deploy/docreader/.env.example` en `deploy/docreader/.env` et renseigner
   `GRPC_AUTH_TOKEN` (généré sur la machine, jamais dans le dépôt). Ce fichier règle pour toutes les instances la
   file d'attente (`DOCREADER_GRPC_MAX_WORKERS`), la taille maximale des fichiers et la liste blanche SSRF.
2. Lancer `./scripts/docreader-partage.sh demarrer` : crée le réseau `gsknora-docreader` et le conteneur du même
   nom, sans port ouvert sur l'hôte et sans rien compiler (l'image vient du PC, comme les autres).
3. Dans le `.env` de chaque instance : `DOCREADER_PARTAGE=1` et le même `GRPC_AUTH_TOKEN`. Au déploiement suivant,
   `deploy-global-it-ss.sh` ajoute `deploy/docker-compose.docreader-partage.yml` : l'app rejoint le réseau, parle à
   `gsknora-docreader:50051`, et le docreader propre à l'instance est arrêté.

Retour en arrière : retirer `DOCREADER_PARTAGE=1` (ou ajouter `COMPOSE_PROFILES=docreader-local`) puis redéployer.
`./scripts/docreader-partage.sh etat` montre le conteneur et les instances raccordées. Après l'envoi d'une nouvelle
image docreader, relancer `./scripts/docreader-partage.sh demarrer` pour qu'il la prenne : les analyses en cours sont
interrompues quelques secondes pour toutes les instances.

## Bac à sable des agents (Docker rootless, sans réseau)

Le bac à sable Docker ne tourne **jamais** sur le Docker principal : monter `/var/run/docker.sock` dans l'app
donnerait root sur toute la machine, donc sur les autres applications du VPS. Il tourne sur un second Docker,
« rootless », sous l'utilisateur sans privilèges `bacasable` :

- il ne voit que les conteneurs des bacs à sable ; son root est remappé sur des uid sans droits (`/etc/subuid`) ;
- son `daemon.json` n'a pas de réseau `bridge` (`"bridge": "none"`) : un bac à sable n'a aucun réseau, et une
  configuration qui demanderait Internet échoue à la création au lieu de l'obtenir ;
- les bibliothèques de bureautique (openpyxl, XlsxWriter, pandas, python-docx, python-pptx, matplotlib,
  reportlab) sont dans l'image : produire un Excel ou un Word ne demande aucun `pip install`.

1. Sur le VPS, une fois : `sudo ./scripts/bac-a-sable-rootless.sh installer` (paquets `uidmap`, `slirp4netns`,
   utilisateur `bacasable`, Docker rootless lancé au démarrage, prise `/srv/bac-a-sable/run/docker.sock`).
2. Depuis le PC : `./scripts/bac-a-sable-rootless.sh envoyer-image` construit `gsms-weknora-sandbox:latest`
   (cible `sandbox`) et la charge dans ce Docker-là. À refaire quand `docker/Dockerfile.sandbox` change.
3. Dans le `.env` de l'instance : `BAC_A_SABLE_ROOTLESS=1`. Au déploiement suivant, `deploy-global-it-ss.sh`
   ajoute `deploy/docker-compose.bac-a-sable-rootless.yml` : l'app reçoit `DOCKER_HOST` vers cette prise et
   `WEKNORA_SANDBOX_DOCKER_ENABLED=true`.
4. Dans l'app, **Paramètres → Bac à sable** : une configuration Docker avec l'image `gsms-weknora-sandbox:latest`,
   l'hôte laissé vide et l'accès Internet désactivé.

`sudo ./scripts/bac-a-sable-rootless.sh etat` montre le démon, l'image et les bacs à sable en cours (réseau `none`).
Retour en arrière : retirer `BAC_A_SABLE_ROOTLESS=1` et redéployer ; le Docker rootless peut rester arrêté
(`systemctl --user stop docker.service` sous `bacasable`).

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
