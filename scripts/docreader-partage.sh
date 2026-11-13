#!/usr/bin/env bash
# Docreader partagé entre les instances GsKnora d'une machine (deploy/docreader/).
#
#   ./scripts/docreader-partage.sh demarrer   # crée le réseau gsknora-docreader et (re)lance le conteneur
#   ./scripts/docreader-partage.sh etat       # état du conteneur et instances raccordées
#
# Ne compile rien : l'image gsms-weknora-docreader doit déjà être présente (construite sur le PC
# et envoyée par ./scripts/deploy-vps.sh). Réglages communs dans deploy/docreader/.env
# (modèle : deploy/docreader/.env.example), jamais commité.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

ENV_FILE=deploy/docreader/.env
COMPOSE=(docker compose -f deploy/docreader/docker-compose.yml --env-file "$ENV_FILE")

case "${1:-}" in
  demarrer)
    if [[ ! -f "$ENV_FILE" ]]; then
      echo "Fichier $ENV_FILE absent : copiez deploy/docreader/.env.example puis renseignez GRPC_AUTH_TOKEN." >&2
      exit 1
    fi
    img="$("${COMPOSE[@]}" config --images docreader)"
    if ! docker image inspect "$img" >/dev/null 2>&1; then
      echo "Image $img absente : envoyez-la d'abord depuis le PC (./scripts/deploy-vps.sh)." >&2
      exit 1
    fi
    "${COMPOSE[@]}" up -d --no-build
    echo "Docreader partagé lancé. Raccordez chaque instance avec DOCREADER_PARTAGE=1 et le même GRPC_AUTH_TOKEN dans son .env."
    ;;
  etat)
    "${COMPOSE[@]}" ps
    echo
    echo "Conteneurs branchés sur le réseau gsknora-docreader :"
    docker network inspect gsknora-docreader -f '{{range .Containers}}{{println .Name}}{{end}}' 2>/dev/null \
      || echo "(réseau absent : le docreader partagé n'a jamais été démarré)"
    ;;
  *)
    echo "Usage: $0 demarrer|etat" >&2
    exit 2
    ;;
esac
