#!/usr/bin/env bash
# Bac à sable des agents sur un Docker « rootless » dédié, sans réseau (deploy/docker-compose.bac-a-sable-rootless.yml).
#
#   sudo ./scripts/bac-a-sable-rootless.sh installer   # sur le VPS, une fois par machine (idempotent)
#   ./scripts/bac-a-sable-rootless.sh envoyer-image     # sur le PC : construit l'image et la charge dans ce Docker
#   sudo ./scripts/bac-a-sable-rootless.sh etat         # sur le VPS : démon, image, bacs à sable en cours
#
# Pourquoi : monter /var/run/docker.sock dans l'app lui donnerait root sur toute la machine. Ce Docker
# tourne sous l'utilisateur sans privilèges BAC_A_SABLE_USER : il ne voit que les bacs à sable, son root
# est remappé (/etc/subuid), et son daemon.json n'a pas de réseau bridge, donc les bacs à sable n'ont
# aucun réseau. L'app y accède par la prise de BAC_A_SABLE_SOCKET_DIR (overlay compose ci-dessus).
#
# Ensuite : BAC_A_SABLE_ROOTLESS=1 dans le .env de l'instance, redéployer, puis dans l'app
# (Paramètres → Bac à sable) une configuration Docker avec l'image gsms-weknora-sandbox:latest,
# l'hôte laissé vide (DOCKER_HOST de l'overlay) et l'accès Internet désactivé.
set -euo pipefail

BAC_A_SABLE_USER="${BAC_A_SABLE_USER:-bacasable}"
BAC_A_SABLE_SOCKET_DIR="${BAC_A_SABLE_SOCKET_DIR:-/srv/bac-a-sable/run}"
VPS_SSH="${VPS_SSH:-vps}"
IMAGE="gsms-weknora-sandbox:${WEKNORA_VERSION:-latest}"
SOCK="unix://${BAC_A_SABLE_SOCKET_DIR}/docker.sock"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"

# Commande lancée sous l'utilisateur du bac à sable, avec sa session systemd.
en_bacasable() {
  local id
  id="$(id -u "$BAC_A_SABLE_USER")"
  sudo -u "$BAC_A_SABLE_USER" -H env XDG_RUNTIME_DIR="/run/user/${id}" \
    DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/${id}/bus" PATH=/usr/bin:/bin:/usr/sbin:/sbin "$@"
}

installer() {
  if [[ "$(id -u)" != 0 ]]; then
    echo "installer doit tourner en root sur le VPS (sudo)." >&2
    exit 1
  fi
  command -v dockerd-rootless-setuptool.sh >/dev/null || {
    echo "dockerd-rootless-setuptool.sh absent : installez docker-ce-rootless-extras." >&2
    exit 1
  }
  DEBIAN_FRONTEND=noninteractive apt-get install -y -q uidmap slirp4netns dbus-user-session >/dev/null
  # Ubuntu 24.04 restreint les espaces de noms utilisateur : le profil AppArmor rootlesskit (livré par
  # le paquet apparmor) les autorise pour /usr/bin/rootlesskit seulement.
  if [[ "$(sysctl -n kernel.apparmor_restrict_unprivileged_userns 2>/dev/null || echo 0)" == 1 ]] \
    && ! grep -qs 'userns' /etc/apparmor.d/rootlesskit; then
    echo "Profil AppArmor /etc/apparmor.d/rootlesskit absent : le Docker rootless ne pourra pas démarrer." >&2
    exit 1
  fi
  if ! id "$BAC_A_SABLE_USER" >/dev/null 2>&1; then
    useradd -m -s /usr/sbin/nologin -c "Docker rootless des bacs a sable GsKnora" "$BAC_A_SABLE_USER"
  fi
  grep -q "^${BAC_A_SABLE_USER}:" /etc/subuid || usermod --add-subuids 100000-165535 --add-subgids 100000-165535 "$BAC_A_SABLE_USER"
  loginctl enable-linger "$BAC_A_SABLE_USER"
  local id home
  id="$(id -u "$BAC_A_SABLE_USER")"
  home="$(getent passwd "$BAC_A_SABLE_USER" | cut -d: -f6)"
  for _ in $(seq 1 20); do [[ -S "/run/user/${id}/bus" ]] && break; sleep 0.5; done
  install -d -o "$BAC_A_SABLE_USER" -g "$BAC_A_SABLE_USER" -m 0750 "$(dirname "$BAC_A_SABLE_SOCKET_DIR")" "$BAC_A_SABLE_SOCKET_DIR"
  if [[ ! -f "${home}/.config/systemd/user/docker.service" ]]; then
    en_bacasable dockerd-rootless-setuptool.sh install
  fi
  install -d -o "$BAC_A_SABLE_USER" -g "$BAC_A_SABLE_USER" "${home}/.config/docker"
  cat >"${home}/.config/docker/daemon.json" <<EOF
{
  "hosts": ["unix:///run/user/${id}/docker.sock", "${SOCK}"],
  "bridge": "none",
  "ip-forward": false,
  "log-driver": "local",
  "log-opts": { "max-size": "10m", "max-file": "3" }
}
EOF
  chown "$BAC_A_SABLE_USER:$BAC_A_SABLE_USER" "${home}/.config/docker/daemon.json"
  en_bacasable systemctl --user enable docker.service >/dev/null
  en_bacasable systemctl --user restart docker.service
  for _ in $(seq 1 30); do [[ -S "${BAC_A_SABLE_SOCKET_DIR}/docker.sock" ]] && break; sleep 1; done
  if [[ ! -S "${BAC_A_SABLE_SOCKET_DIR}/docker.sock" ]]; then
    echo "La prise ${BAC_A_SABLE_SOCKET_DIR}/docker.sock n'est pas apparue (journalctl --user -u docker sous ${BAC_A_SABLE_USER})." >&2
    exit 1
  fi
  if en_bacasable docker -H "$SOCK" network inspect bridge >/dev/null 2>&1; then
    echo "Le réseau bridge existe encore : les bacs à sable auraient Internet. Vérifiez daemon.json." >&2
    exit 1
  fi
  echo "Docker rootless des bacs à sable prêt : ${BAC_A_SABLE_SOCKET_DIR}/docker.sock (utilisateur ${BAC_A_SABLE_USER}, sans réseau bridge)."
  echo "Suite : envoyer l'image depuis le PC (./scripts/bac-a-sable-rootless.sh envoyer-image), puis BAC_A_SABLE_ROOTLESS=1 dans .env et redéployer."
}

envoyer_image() {
  cd "$ROOT"
  # Compose exige le .env cité par env_file pour lire la configuration ; il ne sert pas au build.
  # Variable globale : le trap EXIT s'exécute après la fin de la fonction.
  CREATED_ENV=0
  if [[ ! -e .env ]]; then : >.env; CREATED_ENV=1; fi
  trap 'if [[ "${CREATED_ENV:-0}" == 1 ]]; then rm -f "$ROOT/.env"; fi' EXIT
  echo "==> Build local de ${IMAGE} (cible sandbox de docker/Dockerfile.sandbox)"
  docker compose -f docker-compose.yml --profile full build sandbox
  echo "==> Chargement dans le Docker rootless de ${VPS_SSH} (${BAC_A_SABLE_USER})"
  docker save "$IMAGE" | gzip -1 \
    | ssh -o BatchMode=yes "$VPS_SSH" "gunzip | sudo -u '${BAC_A_SABLE_USER}' docker -H '${SOCK}' load"
  echo "OK : ${IMAGE} est dans le Docker des bacs à sable."
}

etat() {
  en_bacasable systemctl --user is-active docker.service || true
  ls -l "${BAC_A_SABLE_SOCKET_DIR}/docker.sock" 2>/dev/null || echo "Prise absente : ${BAC_A_SABLE_SOCKET_DIR}/docker.sock"
  echo "Réseaux (pas de bridge attendu) :"
  en_bacasable docker -H "$SOCK" network ls --format '  {{.Name}}'
  echo "Images :"
  en_bacasable docker -H "$SOCK" images --format '  {{.Repository}}:{{.Tag}} {{.Size}}'
  echo "Bacs à sable en cours :"
  en_bacasable docker -H "$SOCK" ps --format '  {{.Names}} {{.Status}} réseau={{.Networks}}'
}

case "${1:-}" in
  installer) installer ;;
  envoyer-image) envoyer_image ;;
  etat) etat ;;
  *)
    echo "Usage: $0 installer|envoyer-image|etat" >&2
    exit 2
    ;;
esac
