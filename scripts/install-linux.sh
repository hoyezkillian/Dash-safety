#!/usr/bin/env bash
# Installe l'agent Dash-safety comme service systemd sur un serveur Linux (Debian, Ubuntu, Linux Mint…).
#
# Usage (sur le serveur) :
#   curl -fsSLO https://raw.githubusercontent.com/hoyezkillian/dash-safety/main/scripts/install-linux.sh
#   less install-linux.sh          # toujours lire un script avant de le lancer en root
#   sudo bash install-linux.sh           # dernière version
#   sudo bash install-linux.sh v0.5.3    # ou une version précise
#   sudo DASH_ALLOWED_HOSTS=dash.exemple.me bash install-linux.sh
#                                        # accès à distance derrière Caddy ou Tailscale Serve
#                                        # (voir docs/acces-a-distance.md : mot de passe obligatoire)
#
# Ce que fait le script :
#   1. télécharge le binaire de la page Releases dans /usr/local/bin/dash-safety
#   2. crée un utilisateur système « dash-safety » (sans mot de passe, sans shell)
#      membre des groupes adm et systemd-journal pour lire le journal (connexions SSH, sudo)
#   3. installe le service /etc/systemd/system/dash-safety.service et le démarre
#
# L'agent écoute sur 127.0.0.1:8484 uniquement : on y accède depuis un autre PC par un tunnel SSH
# (voir docs/relier-un-serveur.md). Le jeton est rangé dans /var/lib/dash-safety/token.
set -euo pipefail

REPO="hoyezkillian/dash-safety"
VERSION="${1:-latest}"
BIN=/usr/local/bin/dash-safety
UNIT=/etc/systemd/system/dash-safety.service
SVC_USER=dash-safety

if [[ $EUID -ne 0 ]]; then
  echo "Lance ce script avec sudo : sudo bash $0 $*" >&2
  exit 1
fi

case "$(uname -m)" in
  x86_64) ARCH=amd64 ;;
  aarch64 | arm64) ARCH=arm64 ;;
  *) echo "Architecture non prise en charge : $(uname -m)" >&2; exit 1 ;;
esac

if [[ "$VERSION" == latest ]]; then
  URL="https://github.com/${REPO}/releases/latest/download/dash-safety-linux-${ARCH}"
else
  URL="https://github.com/${REPO}/releases/download/${VERSION}/dash-safety-linux-${ARCH}"
fi

echo "> téléchargement de ${URL}"
TMP="$(mktemp)"
trap 'rm -f "$TMP"' EXIT
curl -fsSL "$URL" -o "$TMP"
install -m 0755 "$TMP" "$BIN"

echo "> utilisateur ${SVC_USER}"
if ! id "$SVC_USER" &>/dev/null; then
  useradd --system --no-create-home --shell /usr/sbin/nologin "$SVC_USER"
fi
for group in adm systemd-journal; do
  getent group "$group" >/dev/null && usermod -aG "$group" "$SVC_USER"
done

echo "> service systemd"
cat > "$UNIT" <<'EOF'
[Unit]
Description=Dash-safety agent (dashboard de surveillance)
Documentation=https://github.com/hoyezkillian/dash-safety
After=network-online.target
Wants=network-online.target

[Service]
User=dash-safety
Group=dash-safety
SupplementaryGroups=adm systemd-journal
# Local uniquement : on passe par un tunnel SSH pour y accéder depuis un autre PC.
Environment=DASH_ADDR=127.0.0.1:8484
Environment=DASH_NO_BROWSER=1
Environment=DASH_TOKEN_FILE=/var/lib/dash-safety/token
ExecStart=/usr/local/bin/dash-safety
Restart=on-failure
RestartSec=5

# /var/lib/dash-safety, créé par systemd et lisible par le service seul
StateDirectory=dash-safety
StateDirectoryMode=0700

# Durcissement : le service ne peut rien modifier sur le système
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=read-only
PrivateTmp=yes
PrivateDevices=yes
ProtectControlGroups=yes
ProtectKernelModules=yes
RestrictSUIDSGID=yes
LockPersonality=yes

[Install]
WantedBy=multi-user.target
EOF

# Accès à distance : le domaine servi par Caddy / Tailscale, et l'IP du visiteur lue
# dans X-Forwarded-For (l'agent ne voit sinon que 127.0.0.1, l'adresse du proxy).
DROPIN=/etc/systemd/system/dash-safety.service.d/acces-distant.conf
if [[ -n "${DASH_ALLOWED_HOSTS:-}" ]]; then
  if [[ ! "$DASH_ALLOWED_HOSTS" =~ ^[A-Za-z0-9.,-]+$ ]]; then
    echo "DASH_ALLOWED_HOSTS : seulement des noms de domaine séparés par des virgules." >&2
    exit 1
  fi
  echo "> accès à distance pour ${DASH_ALLOWED_HOSTS}"
  mkdir -p "$(dirname "$DROPIN")"
  printf '[Service]\nEnvironment=DASH_ALLOWED_HOSTS=%s\nEnvironment=DASH_TRUST_PROXY=1\n' "$DASH_ALLOWED_HOSTS" > "$DROPIN"
fi

# Avec l'accès à distance, l'agent refuse de démarrer sans mot de passe : on le demande ici.
if [[ -f "$DROPIN" && ! -f /var/lib/dash-safety/auth.json ]]; then
  echo "> mot de passe de connexion (accès à distance)"
  install -d -o "$SVC_USER" -g "$SVC_USER" -m 0700 /var/lib/dash-safety
  sudo -u "$SVC_USER" DASH_TOKEN_FILE=/var/lib/dash-safety/token "$BIN" -set-password < /dev/tty
fi

systemctl daemon-reload
systemctl enable dash-safety >/dev/null
systemctl restart dash-safety
sleep 2

if curl -fsS http://127.0.0.1:8484/api/health >/dev/null; then
  echo
  echo "  Dash-safety tourne : systemctl status dash-safety"
  echo "  Accès depuis ton PC : ssh -N -L 8485:127.0.0.1:8484 <toi>@<ip-du-serveur>"
  echo "  puis http://127.0.0.1:8485"
else
  echo "Le service ne répond pas. Regarde : journalctl -u dash-safety -n 50" >&2
  exit 1
fi
