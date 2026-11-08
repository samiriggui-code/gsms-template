#!/usr/bin/env bash
# Remet les données des clients dans l'état d'une sauvegarde faite par sauvegarde.sh.
#
# Usage (sur le serveur, depuis la racine du dépôt) :
#   ./scripts/restaurer-sauvegarde.sh                  liste les sauvegardes
#   ./scripts/restaurer-sauvegarde.sh <sauvegarde>     restaure (nom du dossier, ou chemin)
#
# Étapes : vérification des empreintes, sauvegarde « avant-restauration » de l'état actuel (pour pouvoir
# revenir en arrière), arrêt de l'appli, base recréée depuis base.dump, volumes remis à l'identique, redémarrage.
# Le .env n'est jamais remplacé : sa copie (env.sauvegarde) reste dans le dossier pour le comparer à la main.
# La restauration remplace les données actuelles : le script demande de taper RESTAURER pour confirmer.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=lib/sauvegarde-commun.sh
source "${ROOT}/scripts/lib/sauvegarde-commun.sh"

DIR="$(dossier_sauvegardes)"

if [[ $# -eq 0 ]]; then
  exec "${ROOT}/scripts/sauvegarde.sh" --liste
fi
case "$1" in
  -h | --help)
    sed -n '2,12p' "$0" | sed 's/^# \{0,1\}//'
    exit 0
    ;;
esac

SRC="$1"
[[ -d "$SRC" ]] || SRC="${DIR}/${1}"
SRC="$(cd "$SRC" 2>/dev/null && pwd)" || { echo "Sauvegarde introuvable : $1" >&2; exit 1; }
[[ -f "${SRC}/MANIFESTE" && -f "${SRC}/base.dump" ]] || { echo "Ce dossier n'est pas une sauvegarde complète : ${SRC}" >&2; exit 1; }

journal "Vérification des empreintes"
(cd "$SRC" && sha256sum --quiet -c SHA256SUMS)

pg="$(conteneur_postgres)"
[[ -n "$pg" ]] || { echo "La base Postgres doit être en marche (docker compose up -d postgres)." >&2; exit 1; }
projet="$(projet_compose "$pg")"
image="$(image_outil "$pg")"
volumes="$(sed -n 's/^volumes=//p' "${SRC}/MANIFESTE")"

echo
echo "Restauration de : $(basename "$SRC")"
sed 's/^/    /' "${SRC}/MANIFESTE"
echo
echo "Les données actuelles du projet « ${projet} » (base${volumes:+ et volumes : ${volumes}}) seront remplacées."
echo "Une sauvegarde de l'état actuel est faite d'abord."
read -r -p "Tapez RESTAURER pour continuer : " reponse
[[ "$reponse" == "RESTAURER" ]] || { echo "Annulé, rien n'a changé."; exit 1; }

"${ROOT}/scripts/sauvegarde.sh" avant-restauration
avant="$(find "$DIR" -mindepth 1 -maxdepth 1 -type d -name '*_avant-restauration' | sort | tail -1)"
trap 'echo >&2; echo "Restauration interrompue. L’état d’avant est sauvegardé dans ${avant} :" >&2
  echo "  ./scripts/restaurer-sauvegarde.sh $(basename "${avant}")" >&2' ERR

# Tout ce qui écrit dans la base ou les volumes s'arrête ; Postgres reste en marche.
services="$(compose ps --services --status running | grep -vx postgres || true)"
if [[ -n "$services" ]]; then
  journal "Arrêt : $(tr '\n' ' ' <<<"$services")"
  # shellcheck disable=SC2086
  compose stop $services
fi

journal "Base : recréation depuis base.dump"
docker exec "$pg" sh -c 'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d postgres \
  -c "DROP DATABASE IF EXISTS \"$POSTGRES_DB\" WITH (FORCE)" \
  -c "CREATE DATABASE \"$POSTGRES_DB\" OWNER \"$POSTGRES_USER\" TEMPLATE template0"'
docker exec -i "$pg" sh -c 'exec pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --exit-on-error' <"${SRC}/base.dump"

for v in $volumes; do
  [[ -f "${SRC}/volumes/${v}.tar.gz" ]] || { echo "Archive manquante : volumes/${v}.tar.gz" >&2; exit 1; }
  journal "Volume : ${v}"
  docker volume create "${projet}_${v}" >/dev/null
  docker run --rm --network none --user 0 --entrypoint sh \
    -v "${projet}_${v}:/cible" -v "${SRC}/volumes:/sauvegarde:ro" "$image" \
    -c 'find /cible -mindepth 1 -delete && tar -xzf "/sauvegarde/$1.tar.gz" -C /cible' sh "$v"
done

if [[ -n "$services" ]]; then
  journal "Redémarrage"
  # shellcheck disable=SC2086
  compose start $services
fi
journal "Restauration terminée depuis $(basename "$SRC")."
journal "Le .env n'a pas été touché ; sa copie de l'époque est dans ${SRC}/env.sauvegarde."
