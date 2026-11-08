# shellcheck shell=bash
# Fonctions communes à sauvegarde.sh, restaurer-sauvegarde.sh et installer-sauvegardes.sh.
# À sourcer depuis la racine du dépôt (ROOT doit être défini).
#
# Socle commun à toutes les applis bâties sur gsms-template : rien ici n'est propre à une appli. Ce qui l'est
# (par exemple « un dossier vient d'être clôturé ») vit dans scripts/sauvegarde-declencheurs/.

# env_get CLE : dernière valeur de CLE dans .env (sans exécuter le fichier), vide si absente.
env_get() {
  local key="$1"
  [[ -f "${ROOT}/.env" ]] || return 0
  grep -E "^[[:space:]]*${key}[[:space:]]*=" "${ROOT}/.env" 2>/dev/null | tail -1 \
    | sed -E "s/^[[:space:]]*${key}[[:space:]]*=[[:space:]]*//" \
    | sed -e 's/[[:space:]]*$//' -e "s/^['\"]//" -e "s/['\"]$//" || true
}

# reglage CLE DEFAUT : variable d'environnement, sinon .env, sinon DEFAUT.
reglage() {
  local key="$1" def="$2" v
  v="${!key:-}"
  [[ -n "$v" ]] || v="$(env_get "$key")"
  printf '%s' "${v:-$def}"
}

# Dossier des sauvegardes : à côté du dépôt, jamais dedans (git ne doit jamais les voir).
dossier_sauvegardes() {
  reglage SAUVEGARDE_DIR "$(dirname "${ROOT}")/$(basename "${ROOT}")-sauvegardes"
}

# compose ARGS… : docker compose avec les fichiers du déploiement (ou ceux de COMPOSE_FILE s'il est défini).
compose() {
  if [[ -n "${COMPOSE_FILE:-}" ]]; then
    docker compose --project-directory "${ROOT}" --env-file "${ROOT}/.env" "$@"
  else
    docker compose --project-directory "${ROOT}" --env-file "${ROOT}/.env" \
      -f "${ROOT}/docker-compose.yml" \
      -f "${ROOT}/deploy/docker-compose.traefik.yml" \
      -f "${ROOT}/deploy/docker-compose.traefik.gsms.yml" "$@"
  fi
}

# Conteneur Postgres en marche (vide s'il ne tourne pas).
conteneur_postgres() {
  compose ps -q --status running postgres 2>/dev/null | head -1
}

# Nom du projet Compose (préfixe des volumes), lu sur le conteneur lui-même.
projet_compose() {
  docker inspect -f '{{index .Config.Labels "com.docker.compose.project"}}' "$1"
}

# Image déjà présente sur le serveur, utilisée pour archiver les volumes sans rien télécharger.
image_outil() {
  docker inspect -f '{{.Config.Image}}' "$1"
}

# Volumes de données des clients : fichiers déposés, stockage objet, bases de vecteurs, graphe.
# La base Postgres n'y est pas : elle est sauvegardée par pg_dump, seule copie cohérente d'une base en marche.
VOLUMES_DONNEES=(data-files minio_data qdrant_data milvus_data weaviate_data neo4j-data)

# psql_base ARGS… : psql dans le conteneur Postgres, sur la base de l'appli.
psql_base() {
  local cid="$1"
  shift
  docker exec -i "$cid" sh -c 'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" "$@"' psql "$@"
}

horodatage() { date -u +%Y-%m-%dT%H:%M:%SZ; }
journal() { printf '[%s] %s\n' "$(horodatage)" "$*"; }
