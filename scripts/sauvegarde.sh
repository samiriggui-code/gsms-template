#!/usr/bin/env bash
# Sauvegarde des données des clients : la base Postgres (bases de connaissances, documents, agents,
# conversations, comptes, données des applis), les volumes de fichiers et de vecteurs, et une copie du .env.
#
# Usage (sur le serveur, depuis la racine du dépôt) :
#   ./scripts/sauvegarde.sh                       sauvegarde manuelle
#   ./scripts/sauvegarde.sh avant-mise-a-jour     appelée par deploy-global-it-ss.sh avant chaque mise à jour
#   ./scripts/sauvegarde.sh --planifiee           appelée chaque nuit par cron (installer-sauvegardes.sh) :
#                                                 sauvegarde hebdomadaire le jour prévu, et sauvegarde quand un
#                                                 déclencheur le demande (scripts/sauvegarde-declencheurs/)
#   ./scripts/sauvegarde.sh --liste               sauvegardes présentes
#
# Chaque sauvegarde est un dossier <date>_<type> dans SAUVEGARDE_DIR (par défaut ../<dépôt>-sauvegardes,
# hors du dépôt), avec base.dump, roles.sql, volumes/*.tar.gz, env.sauvegarde, MANIFESTE et SHA256SUMS.
# Elle est écrite à part puis renommée : un dossier visible est toujours complet et vérifié.
# Seules les plus anciennes du même type sont supprimées, au-delà du nombre à garder (réglages ci-dessous).
#
# Réglages (variables d'environnement ou .env) :
#   SAUVEGARDE_DIR                  dossier des sauvegardes
#   SAUVEGARDE_GARDER_<TYPE>        nombre gardé par type (ex. SAUVEGARDE_GARDER_HEBDO=8) ; défaut ci-dessous
#   SAUVEGARDE_JOUR_HEBDO           jour de la sauvegarde hebdomadaire, 1 = lundi … 7 = dimanche (défaut 7)
#   SAUVEGARDE_ESPACE_MIN_MO        espace libre exigé en plus de la taille de la base (défaut 1024)
set -euo pipefail
umask 077  # la sauvegarde contient des données personnelles et le .env

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=lib/sauvegarde-commun.sh
source "${ROOT}/scripts/lib/sauvegarde-commun.sh"

DIR="$(dossier_sauvegardes)"

garder_par_defaut() {
  case "$1" in
    hebdo) echo 8 ;;
    avant-mise-a-jour) echo 10 ;;
    avant-restauration) echo 5 ;;
    *) echo 10 ;;
  esac
}

lister() {
  [[ -d "$DIR" ]] || { echo "Aucune sauvegarde (${DIR} n'existe pas)."; return 0; }
  local n=0 d
  for d in "$DIR"/*_*/; do
    [[ -f "${d}MANIFESTE" ]] || continue
    printf '%s  %s\n' "$(du -sh "$d" | cut -f1)" "$(basename "$d")"
    n=$((n + 1))
  done
  [[ $n -gt 0 ]] || echo "Aucune sauvegarde dans ${DIR}."
}

# rotation TYPE : garde les GARDER plus récentes de ce type, supprime les plus anciennes.
rotation() {
  local type="$1" cle garder
  cle="SAUVEGARDE_GARDER_$(tr '[:lower:]-' '[:upper:]_' <<<"$type")"
  garder="$(reglage "$cle" "$(garder_par_defaut "$type")")"
  [[ "$garder" =~ ^[0-9]+$ && "$garder" -ge 1 ]] || garder="$(garder_par_defaut "$type")"
  local -a liste=()
  local d i
  # Les noms commencent par la date : l'ordre alphabétique est l'ordre chronologique.
  for d in "$DIR"/*_"$type"; do
    [[ -f "${d}/MANIFESTE" ]] && liste=("$d" "${liste[@]}")
  done
  for ((i = garder; i < ${#liste[@]}; i++)); do
    journal "Rotation (${type}, ${garder} gardées) : suppression de $(basename "${liste[$i]}")"
    rm -rf -- "${liste[$i]}"
  done
}

# sauvegarder TYPE : une sauvegarde complète. Code 3 si aucune base ne tourne (rien à sauvegarder).
sauvegarder() {
  local type="$1"
  [[ "$type" =~ ^[a-z][a-z0-9-]*$ ]] || { echo "Type de sauvegarde invalide : ${type}" >&2; return 2; }

  local pg
  pg="$(conteneur_postgres)"
  if [[ -z "$pg" ]]; then
    journal "Aucune base Postgres en marche : rien à sauvegarder."
    return 3
  fi
  local projet image
  projet="$(projet_compose "$pg")"
  image="$(image_outil "$pg")"

  mkdir -p "$DIR"
  chmod 700 "$DIR"

  # Espace disque : au moins la taille de la base, plus une marge.
  local taille_base libre marge
  taille_base="$(psql_base "$pg" -tAc 'SELECT pg_database_size(current_database())')"
  libre="$(df -Pk "$DIR" | awk 'NR==2 {print $4 * 1024}')"
  marge=$(( $(reglage SAUVEGARDE_ESPACE_MIN_MO 1024) * 1024 * 1024 ))
  if (( libre < taille_base + marge )); then
    echo "Espace disque insuffisant dans ${DIR} : $((libre / 1048576)) Mo libres," \
      "il en faut au moins $(((taille_base + marge) / 1048576))." >&2
    return 1
  fi

  local nom tmp
  nom="$(date -u +%Y-%m-%dT%H%M%SZ)_${type}"
  tmp="${DIR}/.en-cours_${nom}"
  rm -rf -- "$tmp"
  mkdir -p "${tmp}/volumes"
  # Une sauvegarde interrompue ne laisse qu'un dossier caché, supprimé ici.
  trap 'rm -rf -- "'"$tmp"'"' EXIT

  journal "Sauvegarde ${nom} (projet ${projet})"

  journal "Base : pg_dump"
  docker exec "$pg" sh -c 'exec pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' >"${tmp}/base.dump"
  # Le fichier doit se relire : une sauvegarde qu'on ne peut pas restaurer ne sert à rien.
  docker exec -i "$pg" pg_restore -l >/dev/null <"${tmp}/base.dump"
  docker exec "$pg" sh -c 'exec pg_dumpall -U "$POSTGRES_USER" --roles-only' >"${tmp}/roles.sql"

  local v vol volumes_sauves=()
  for v in "${VOLUMES_DONNEES[@]}"; do
    vol="${projet}_${v}"
    docker volume inspect "$vol" >/dev/null 2>&1 || continue
    journal "Volume : ${v}"
    docker run --rm --network none --user 0 --entrypoint sh \
      -v "${vol}:/source:ro" -v "${tmp}/volumes:/sauvegarde" "$image" \
      -c 'tar -czf "/sauvegarde/$1.tar.gz" -C /source . && chown "$2" "/sauvegarde/$1.tar.gz"' \
      sh "$v" "$(id -u):$(id -g)"
    volumes_sauves+=("$v")
  done

  if [[ -f "${ROOT}/.env" ]]; then
    cp -p "${ROOT}/.env" "${tmp}/env.sauvegarde"
    chmod 600 "${tmp}/env.sauvegarde"
  fi

  {
    echo "date=$(horodatage)"
    echo "type=${type}"
    echo "projet=${projet}"
    echo "commit=$(git -C "$ROOT" rev-parse --short HEAD 2>/dev/null || echo inconnu)"
    echo "image_postgres=${image}"
    echo "taille_base_octets=${taille_base}"
    echo "volumes=${volumes_sauves[*]:-}"
  } >"${tmp}/MANIFESTE"
  (cd "$tmp" && find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum >SHA256SUMS)

  mv -- "$tmp" "${DIR}/${nom}"
  trap - EXIT
  journal "Sauvegarde terminée : ${DIR}/${nom} ($(du -sh "${DIR}/${nom}" | cut -f1))"
  rotation "$type"
}

# Déclencheurs : scripts/sauvegarde-declencheurs/<appli>.<type>.sql rend un nombre ; plus de 0 = sauvegarder.
# La requête reçoit :'depuis', la date (AAAA-MM-JJ) du dernier passage de ce déclencheur.
declencheurs() {
  local pg="$1" fichier base type etat depuis aujourdhui n a_faire=()
  aujourdhui="$(date +%Y-%m-%d)"
  mkdir -p "${DIR}/.declencheurs"
  for fichier in "${ROOT}"/scripts/sauvegarde-declencheurs/*.sql; do
    [[ -f "$fichier" ]] || continue
    base="$(basename "$fichier" .sql)"
    type="${base#*.}"
    etat="${DIR}/.declencheurs/${base}"
    depuis="$(cat "$etat" 2>/dev/null || true)"
    if [[ ! "$depuis" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]]; then
      # Premier passage : on part d'aujourd'hui, sans rattrapage du passé.
      echo "$aujourdhui" >"$etat"
      continue
    fi
    n="$(psql_base "$pg" -tA -v depuis="$depuis" <"$fichier" | tail -1)"
    if [[ "$n" =~ ^[0-9]+$ && "$n" -gt 0 ]]; then
      journal "Déclencheur ${base} : ${n} depuis le ${depuis}" >&2
      a_faire+=("$type")
    fi
    echo "$aujourdhui" >"$etat"
  done
  printf '%s\n' "${a_faire[@]}" | sort -u | sed '/^$/d'
}

planifiee() {
  local pg jour types=() t
  pg="$(conteneur_postgres)"
  if [[ -z "$pg" ]]; then
    journal "Aucune base Postgres en marche : rien à sauvegarder."
    return 0
  fi
  jour="$(reglage SAUVEGARDE_JOUR_HEBDO 7)"
  if [[ "$(date +%u)" == "$jour" ]] && ! compgen -G "${DIR}/$(date -u +%Y-%m-%d)T*_hebdo" >/dev/null; then
    types+=(hebdo)
  fi
  while IFS= read -r t; do types+=("$t"); done < <(declencheurs "$pg")
  if [[ ${#types[@]} -eq 0 ]]; then
    journal "Rien à sauvegarder cette nuit."
    return 0
  fi
  # Une seule copie par nuit suffit : la première raison donne son nom, elle compte pour les autres.
  sauvegarder "${types[0]}"
}

# Un seul passage à la fois (cron et déploiement peuvent tomber ensemble).
verrou() {
  mkdir -p "$DIR"
  chmod 700 "$DIR"
  exec 9>"${DIR}/.verrou"
  if ! flock -w 1800 9; then
    echo "Une autre sauvegarde est en cours depuis plus de 30 minutes." >&2
    exit 1
  fi
}

case "${1:-manuelle}" in
  -h | --help) sed -n '2,24p' "$0" | sed 's/^# \{0,1\}//' ;;
  --liste) lister ;;
  --planifiee)
    verrou
    planifiee
    ;;
  -*)
    echo "Option inconnue : $1" >&2
    exit 2
    ;;
  *)
    verrou
    sauvegarder "${1:-manuelle}"
    ;;
esac
