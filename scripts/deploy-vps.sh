#!/usr/bin/env bash
# Met à jour /opt/global-it-ss : homepage + docs (site) + app WeKnora.
#
# Par défaut, les images (site, frontend, app, docreader) sont construites sur CE PC, puis envoyées
# au VPS (docker save | ssh | docker load). Le VPS ne compile rien : il récupère le code, sauvegarde
# les données et redémarre avec `up -d --no-build`. --build-sur-vps garde l'ancien mode, à éviter
# (la compilation charge le serveur de production).
set -euo pipefail

VPS_SSH="${VPS_SSH:-vps}"
VPS_APP_DIR="${VPS_APP_DIR:-/opt/global-it-ss}"
GIT_REF="${GIT_REF:-main}"

NO_CACHE=()
SANS_SAUVEGARDE=()
BUILD_SUR_VPS=0
for arg in "$@"; do
  case "$arg" in
    --no-cache) NO_CACHE=(--no-cache) ;;
    --sans-sauvegarde) SANS_SAUVEGARDE=(--sans-sauvegarde) ;;
    --build-sur-vps) BUILD_SUR_VPS=1 ;;
    -h|--help)
      echo "Usage: [VPS_SSH=vps] [GIT_REF=main] $0 [--no-cache] [--sans-sauvegarde] [--build-sur-vps]"
      echo "Construit les images sur ce PC et les envoie au VPS, qui ne compile rien."
      echo "Sauvegarde les données des clients avant la mise à jour (voir deploy/sauvegardes.md)."
      echo "--build-sur-vps : ancien mode, le VPS compile lui-même (déconseillé, charge le serveur)."
      exit 0
      ;;
    *) echo "Option inconnue: $arg" >&2; exit 2 ;;
  esac
done

if [[ ! "$GIT_REF" =~ ^[A-Za-z0-9._/-]+$ || "$GIT_REF" == -* || "$GIT_REF" == *..* ]]; then
  echo "GIT_REF invalide: $GIT_REF" >&2
  exit 2
fi

ssh_vps() { ssh -o BatchMode=yes -o ConnectTimeout=20 "$VPS_SSH" "$@"; }

DEPLOY_ARGS=("${NO_CACHE[@]}" "${SANS_SAUVEGARDE[@]}")

if [[ "$BUILD_SUR_VPS" == 0 ]]; then
  ROOT="$(cd "$(dirname "$0")/.." && pwd)"
  cd "$ROOT"

  # 1. Le code construit ici doit être exactement celui que le VPS va récupérer.
  echo "==> Vérification du dépôt local (origin/${GIT_REF})"
  git fetch origin "$GIT_REF"
  if [[ "$(git rev-parse HEAD)" != "$(git rev-parse FETCH_HEAD)" ]]; then
    echo "Le dépôt local n'est pas sur origin/${GIT_REF}. Lancez : git checkout ${GIT_REF} && git pull --ff-only" >&2
    exit 1
  fi
  # website-docs/homepage/next-env.d.ts est régénéré par Next en local : il n'entre pas dans la comparaison.
  if [[ -n "$(git status --porcelain --untracked-files=no -- . ':!website-docs/homepage/next-env.d.ts')" ]]; then
    echo "Fichiers suivis modifiés dans le dépôt local : les images ne correspondraient pas au commit." >&2
    git status --short --untracked-files=no >&2
    exit 1
  fi

  # 2. Même architecture des deux côtés, sinon les images ne tournent pas sur le VPS.
  LOCAL_ARCH="$(uname -m)"
  VPS_ARCH="$(ssh_vps uname -m)"
  if [[ "$LOCAL_ARCH" != "$VPS_ARCH" ]]; then
    echo "Architecture différente : PC ${LOCAL_ARCH}, VPS ${VPS_ARCH}. Utilisez --build-sur-vps ou buildx." >&2
    exit 1
  fi

  # 3. Réglages de build lus dans le .env du VPS (lecture seule, aucune clé secrète : liste fermée).
  WORK="$(mktemp -d)"
  CREATED_ENV=0
  cleanup() {
    rm -rf "$WORK"
    if [[ "$CREATED_ENV" == 1 ]]; then rm -f "$ROOT/.env"; fi
  }
  trap cleanup EXIT
  BUILD_KEYS='WEKNORA_VERSION|NEXT_PUBLIC_SITE_URL|NEXT_PUBLIC_APP_URL|DOCS_BASE_URL|WITH_ANYDOC|WEKNORA_SKIP_SITE_LINK_CHECK|NODE_MAX_OLD_SPACE_SIZE|NPM_REGISTRY|APK_MIRROR_ARG|APT_MIRROR|PLAYWRIGHT_DOWNLOAD_HOST|PLAYWRIGHT_WEBKIT_DOWNLOAD_HOST'
  ssh_vps "grep -E '^[[:space:]]*(${BUILD_KEYS})[[:space:]]*=' '${VPS_APP_DIR}/.env' || true" >"$WORK/build.env"
  echo "Réglages de build repris du VPS : $(cut -d= -f1 "$WORK/build.env" | tr -d ' ' | tr '\n' ' ')"

  # Compose exige le .env cité par env_file pour lire la configuration ; il ne sert pas au build.
  if [[ ! -e .env ]]; then
    : >.env
    CREATED_ENV=1
  fi
  COMPOSE=(docker compose --env-file "$WORK/build.env" -f docker-compose.yml)

  # 4. Build local, avec les mêmes informations de version que sur le VPS.
  eval "$(./scripts/get_version.sh env)"
  export VERSION_ARG="${VERSION:-unknown}" COMMIT_ID_ARG="${COMMIT_ID:-unknown}"
  export BUILD_TIME_ARG="${BUILD_TIME:-}" VITE_FRONTEND_COMMIT="${COMMIT_ID:-unknown}"
  [[ "${GO_VERSION:-unknown}" != unknown ]] && export GO_VERSION_ARG="${GO_VERSION}"
  echo "==> Build local (site, frontend, app, docreader) version=${VERSION_ARG} commit=${COMMIT_ID_ARG}"
  "${COMPOSE[@]}" build "${NO_CACHE[@]}" site frontend app docreader

  mapfile -t IMAGES < <("${COMPOSE[@]}" config --images site frontend app docreader | grep -E '^gsms-' | sort -u)
  if [[ ${#IMAGES[@]} -ne 4 ]]; then
    echo "Attendu 4 images gsms-*, trouvé ${#IMAGES[@]} : ${IMAGES[*]:-aucune}" >&2
    exit 1
  fi

  # 5. N'envoyer que les images qui diffèrent de celles déjà présentes sur le VPS.
  TO_SEND=()
  for img in "${IMAGES[@]}"; do
    local_id="$(docker image inspect -f '{{.Id}}' "$img")"
    remote_id="$(ssh_vps "docker image inspect -f '{{.Id}}' '$img' 2>/dev/null || true")"
    if [[ "$local_id" == "$remote_id" ]]; then
      echo "  $img : identique sur le VPS, non envoyée"
    else
      TO_SEND+=("$img")
    fi
  done
  if [[ ${#TO_SEND[@]} -gt 0 ]]; then
    echo "==> Envoi au VPS : ${TO_SEND[*]}"
    docker save "${TO_SEND[@]}" | gzip -1 | ssh_vps 'gunzip | docker load'
  fi

  # Plus rien à compiler côté VPS : --no-cache ne lui sert plus.
  DEPLOY_ARGS=("${SANS_SAUVEGARDE[@]}" --images-pretes)
fi

REMOTE_CMD="set -euo pipefail
cd '$VPS_APP_DIR'
cp -a .env \".env.bak.\$(date -u +%Y%m%dT%H%M%SZ)\"
git fetch origin
git checkout '$GIT_REF'
git pull --ff-only origin '$GIT_REF'
unset COMPOSE_PROJECT_NAME
chmod +x ./scripts/deploy-global-it-ss.sh
GIT_DEPLOY_REF='$GIT_REF' ./scripts/deploy-global-it-ss.sh ${DEPLOY_ARGS[*]:-}"

echo "==> ${VPS_SSH}:${VPS_APP_DIR} ref=${GIT_REF}"
ssh_vps "$REMOTE_CMD"
echo "OK"
