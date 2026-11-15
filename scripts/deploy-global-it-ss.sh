#!/usr/bin/env bash
# VPS entrypoint for global-it-ss on the shared GSMS Traefik host.
# Builds site (website-docs: homepage + /docs/), frontend, app and docreader from repo sources,
# then starts the stack without implicit pulls/rebuilds.
#
# Requires .env with at least secrets and Traefik vars (see deploy/deploy-global-it-ss-vps.md).
# Set COMPOSE_PROJECT_NAME=globalitss in .env so containers/volumes stay isolated (Compose reads it from .env).
#
# Usage:
#   ./scripts/deploy-global-it-ss.sh
#   ./scripts/deploy-global-it-ss.sh --no-cache
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

COMPOSE_FILES=(
  --env-file .env
  -f docker-compose.yml
  -f deploy/docker-compose.traefik.yml
  -f deploy/docker-compose.traefik.gsms.yml
)

usage() {
  cat <<'EOF'
Usage: ./scripts/deploy-global-it-ss.sh [--no-cache] [--sans-sauvegarde] [--images-pretes]

  Validates the three-file Compose stack (includes deploy/docker-compose.traefik.gsms.yml:
  project-prefixed container names, no published app port), builds site,
  frontend, app and docreader locally, then runs `up -d --no-build --remove-orphans` (drops the legacy
  landing container). Does not pull any of them.

  Before restarting the stack, saves the clients' data (./scripts/sauvegarde.sh avant-mise-a-jour) and
  stops if the backup fails. --sans-sauvegarde skips it (emergencies only). Afterwards, makes sure the
  nightly backup is scheduled (./scripts/installer-sauvegardes.sh). See deploy/sauvegardes.md.

  --images-pretes skips the build: the four gsms-* images were built elsewhere (the PC, through
  ./scripts/deploy-vps.sh) and loaded with `docker load`. The script stops if one is missing.

  DOCREADER_PARTAGE=1 in .env connects the instance to the shared docreader
  (deploy/docreader/, network gsknora-docreader) instead of its own; see docs/deploy-vps.md.

  BAC_A_SABLE_ROOTLESS=1 in .env runs the agents' sandbox on the dedicated rootless Docker
  (scripts/bac-a-sable-rootless.sh), never on /var/run/docker.sock; see docs/deploy-vps.md.

  GIT_DEPLOY_REF (default: main) selects the branch fast-forwarded before the build.

  COMPOSE_PROJECT_NAME (typically globalitss) must be set in .env — not passed on the CLI.
EOF
}

NO_CACHE=()
SANS_SAUVEGARDE=0
IMAGES_PRETES=0
while [[ $# -gt 0 ]]; do
  case "$1" in
    --no-cache)
      NO_CACHE=(--no-cache)
      shift
      ;;
    --sans-sauvegarde)
      SANS_SAUVEGARDE=1
      shift
      ;;
    --images-pretes)
      IMAGES_PRETES=1
      shift
      ;;
    -h | --help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if [[ ! -f .env ]]; then
  echo "Missing .env in ${ROOT}. Copy .env.example or run ./scripts/bootstrap-global-it-ss-env.sh" >&2
  exit 1
fi

# Parse COMPOSE_PROJECT_NAME from .env (last assignment wins). Avoid bare `grep … | …` under pipefail.
PROJECT_NAME=""
if grep -qE '^[[:space:]]*COMPOSE_PROJECT_NAME[[:space:]]*=' .env 2>/dev/null; then
  PROJECT_NAME="$(
    grep -E '^[[:space:]]*COMPOSE_PROJECT_NAME[[:space:]]*=' .env | tail -1 \
      | sed -E 's/^[[:space:]]*COMPOSE_PROJECT_NAME[[:space:]]*=[[:space:]]*//' \
      | sed -e 's/[[:space:]]*$//' -e "s/^['\"]//" -e "s/['\"]$//"
  )"
fi

if [[ -n "${COMPOSE_PROJECT_NAME:-}" ]]; then
  if [[ -z "${PROJECT_NAME}" ]]; then
    echo "COMPOSE_PROJECT_NAME is set in the shell (${COMPOSE_PROJECT_NAME}) but missing in .env." >&2
    echo "Unset it (unset COMPOSE_PROJECT_NAME) or add COMPOSE_PROJECT_NAME=… to .env." >&2
    exit 1
  fi
  if [[ "${COMPOSE_PROJECT_NAME}" != "${PROJECT_NAME}" ]]; then
    echo "COMPOSE_PROJECT_NAME mismatch: shell=${COMPOSE_PROJECT_NAME} .env=${PROJECT_NAME}." >&2
    echo "Compose reads .env in this directory; an exported name would override it and attach the wrong volumes." >&2
    echo "Run: unset COMPOSE_PROJECT_NAME   (or export the same value as in .env)" >&2
    exit 1
  fi
fi

REQUIRED_PROJECT_NAME=globalitss
if [[ -z "${PROJECT_NAME}" ]]; then
  echo "COMPOSE_PROJECT_NAME must be set in .env (required: ${REQUIRED_PROJECT_NAME})." >&2
  exit 1
fi
if [[ "${PROJECT_NAME}" != "${REQUIRED_PROJECT_NAME}" ]]; then
  echo "COMPOSE_PROJECT_NAME in .env is '${PROJECT_NAME}'; this deploy requires '${REQUIRED_PROJECT_NAME}'." >&2
  exit 1
fi
echo "Using COMPOSE_PROJECT_NAME=${PROJECT_NAME} (from .env)"

if [[ -d .git ]]; then
  BR="${GIT_DEPLOY_REF:-main}"
  echo "Syncing git (origin/${BR})…"
  export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0="${ROOT}"
  git fetch origin
  git checkout "${BR}"
  git pull --ff-only origin "${BR}" || {
    echo "git pull failed — commit/push local changes or fix conflicts before deploy" >&2
    exit 1
  }
fi

# Docreader partagé (deploy/docreader/) : DOCREADER_PARTAGE=1 dans .env raccorde l'instance au
# docreader commun au lieu du sien (overlay deploy/docker-compose.docreader-partage.yml).
# Last assignment of KEY in .env, quotes removed (empty if absent).
env_get() {
  local key="$1"
  if grep -qE "^[[:space:]]*${key}[[:space:]]*=" .env 2>/dev/null; then
    grep -E "^[[:space:]]*${key}[[:space:]]*=" .env | tail -1 \
      | sed -E "s/^[[:space:]]*${key}[[:space:]]*=[[:space:]]*//" \
      | sed -e 's/[[:space:]]*$//' -e "s/^['\"]//" -e "s/['\"]$//"
  fi
}
DOCREADER_PARTAGE="$(env_get DOCREADER_PARTAGE)"
PROFILES_ACTIFS="${COMPOSE_PROFILES:-$(env_get COMPOSE_PROFILES)}"
if [[ "${DOCREADER_PARTAGE}" == 1 ]]; then
  if ! docker network inspect gsknora-docreader >/dev/null 2>&1; then
    echo "DOCREADER_PARTAGE=1 mais le réseau gsknora-docreader n'existe pas : démarrez d'abord le docreader partagé" >&2
    echo "(docker compose -f deploy/docreader/docker-compose.yml --env-file deploy/docreader/.env up -d --no-build)." >&2
    exit 1
  fi
  COMPOSE_FILES+=(-f deploy/docker-compose.docreader-partage.yml)
  echo "Docreader partagé : l'instance utilise gsknora-docreader (DOCREADER_PARTAGE=1)."
fi

# Bac à sable sur le Docker rootless dédié (scripts/bac-a-sable-rootless.sh) : BAC_A_SABLE_ROOTLESS=1
# dans .env monte sa prise dans l'app (overlay deploy/docker-compose.bac-a-sable-rootless.yml).
# Jamais /var/run/docker.sock.
BAC_A_SABLE_ROOTLESS="$(env_get BAC_A_SABLE_ROOTLESS)"
if [[ "${BAC_A_SABLE_ROOTLESS}" == 1 ]]; then
  BAC_A_SABLE_SOCKET_DIR="$(env_get BAC_A_SABLE_SOCKET_DIR)"
  BAC_A_SABLE_SOCKET_DIR="${BAC_A_SABLE_SOCKET_DIR:-/srv/bac-a-sable/run}"
  if [[ ! -S "${BAC_A_SABLE_SOCKET_DIR}/docker.sock" ]]; then
    echo "BAC_A_SABLE_ROOTLESS=1 mais ${BAC_A_SABLE_SOCKET_DIR}/docker.sock n'existe pas : installez d'abord le Docker" >&2
    echo "rootless des bacs à sable (sudo ./scripts/bac-a-sable-rootless.sh installer)." >&2
    exit 1
  fi
  COMPOSE_FILES+=(-f deploy/docker-compose.bac-a-sable-rootless.yml)
  echo "Bac à sable : Docker rootless dédié (${BAC_A_SABLE_SOCKET_DIR}/docker.sock, BAC_A_SABLE_ROOTLESS=1)."
fi

echo "Validating Compose configuration…"
docker compose "${COMPOSE_FILES[@]}" config >/dev/null

# Build metadata for the system-info page: the build contexts contain no .git, so
# version and commit must come from here (same values as start_all.sh).
eval "$(./scripts/get_version.sh env)"
export VERSION_ARG="${VERSION:-unknown}" COMMIT_ID_ARG="${COMMIT_ID:-unknown}"
export BUILD_TIME_ARG="${BUILD_TIME:-}" VITE_FRONTEND_COMMIT="${COMMIT_ID:-unknown}"
# GO_VERSION_ARG stays unset unless Go is on the host: the builder fills it in.
[[ "${GO_VERSION:-unknown}" != unknown ]] && export GO_VERSION_ARG="${GO_VERSION}"
echo "Build info: version=${VERSION_ARG} commit=${COMMIT_ID_ARG} time=${BUILD_TIME_ARG}"

if [[ "${IMAGES_PRETES}" == 1 ]]; then
  echo "Images prêtes : pas de build sur ce serveur. Vérification des images chargées…"
  # config --images also lists dependencies (postgres, redis): keep only the gsms-* images built here.
  mapfile -t GSMS_IMAGES < <(docker compose "${COMPOSE_FILES[@]}" config --images site frontend app docreader | grep -E '^gsms-' | sort -u)
  if [[ ${#GSMS_IMAGES[@]} -ne 4 ]]; then
    echo "Attendu 4 images gsms-*, trouvé ${#GSMS_IMAGES[@]} : ${GSMS_IMAGES[*]:-aucune}" >&2
    exit 1
  fi
  for img in "${GSMS_IMAGES[@]}"; do
    if ! docker image inspect "${img}" >/dev/null 2>&1; then
      echo "Image ${img} absente : chargez-la d'abord (./scripts/deploy-vps.sh depuis le PC)." >&2
      exit 1
    fi
    echo "  ${img} présente"
  done
else
  echo "Building site, frontend, app and docreader (local gsms-* images)…"
  docker compose "${COMPOSE_FILES[@]}" build "${NO_CACHE[@]}" site frontend app docreader
fi

# Sauvegarde des données des clients juste avant le redémarrage (les migrations passent au démarrage).
if [[ "${SANS_SAUVEGARDE}" == 1 ]]; then
  echo "Sauvegarde avant mise à jour sautée (--sans-sauvegarde)."
else
  echo "Sauvegarde des données avant mise à jour…"
  rc=0
  ./scripts/sauvegarde.sh avant-mise-a-jour || rc=$?
  if [[ $rc -ne 0 && $rc -ne 3 ]]; then
    echo "Sauvegarde échouée : mise à jour arrêtée, l'appli en place continue de tourner." >&2
    exit 1
  fi
fi

echo "Starting stack (up -d --no-build; no pull for locally built images; removes legacy landing)…"
docker compose "${COMPOSE_FILES[@]}" up -d --no-build --remove-orphans

# En mode partagé, l'ancien docreader de l'instance (sans état) ne sert plus : on l'arrête,
# sauf si COMPOSE_PROFILES=docreader-local le garde volontairement.
if [[ "${DOCREADER_PARTAGE}" == 1 && ",${PROFILES_ACTIFS}," != *",docreader-local,"* ]]; then
  docker compose "${COMPOSE_FILES[@]}" --profile docreader-local rm -sf docreader >/dev/null 2>&1 || true
fi

./scripts/installer-sauvegardes.sh || echo "Sauvegarde de nuit non programmée (voir deploy/sauvegardes.md)." >&2

echo "Deploy finished. Verify: docker ps --filter name=${PROJECT_NAME:-globalitss}"
