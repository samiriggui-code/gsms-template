#!/usr/bin/env bash
# Programme la sauvegarde de nuit (sauvegarde.sh --planifiee) dans la crontab de l'utilisateur du serveur.
# Sans effet si la ligne est déjà là ; appelé par deploy-global-it-ss.sh après chaque mise à jour.
#
# Réglage : SAUVEGARDE_HEURE (HH:MM, heure du serveur, défaut 02:30).
#   ./scripts/installer-sauvegardes.sh             installe ou met à jour la ligne
#   ./scripts/installer-sauvegardes.sh --retirer   retire la ligne
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=lib/sauvegarde-commun.sh
source "${ROOT}/scripts/lib/sauvegarde-commun.sh"

if ! command -v crontab >/dev/null 2>&1; then
  echo "crontab absent : sauvegarde de nuit non programmée (installer cron, puis relancer ce script)." >&2
  exit 0
fi

DIR="$(dossier_sauvegardes)"
MARQUE="# gsms-sauvegardes ${ROOT}"
heure="$(reglage SAUVEGARDE_HEURE 02:30)"
if [[ ! "$heure" =~ ^([01][0-9]|2[0-3]):([0-5][0-9])$ ]]; then
  echo "SAUVEGARDE_HEURE invalide : ${heure} (attendu HH:MM)" >&2
  exit 1
fi
h="$((10#${BASH_REMATCH[1]}))"
m="$((10#${BASH_REMATCH[2]}))"

actuelle="$(crontab -l 2>/dev/null || true)"
autres="$(grep -vF "$MARQUE" <<<"$actuelle" || true)"

if [[ "${1:-}" == "--retirer" ]]; then
  printf '%s\n' "$autres" | sed '/^$/d' | crontab -
  echo "Sauvegarde de nuit retirée."
  exit 0
fi

mkdir -p "$DIR"
chmod 700 "$DIR"
ligne="${m} ${h} * * * cd '${ROOT}' && ./scripts/sauvegarde.sh --planifiee >> '${DIR}/journal.log' 2>&1 ${MARQUE}"
if grep -qxF "$ligne" <<<"$actuelle"; then
  echo "Sauvegarde de nuit déjà programmée à ${heure}."
  exit 0
fi
{ printf '%s\n' "$autres" | sed '/^$/d'; echo "$ligne"; } | crontab -
echo "Sauvegarde de nuit programmée à ${heure} (journal : ${DIR}/journal.log)."
