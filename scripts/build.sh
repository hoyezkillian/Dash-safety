#!/usr/bin/env bash
# Construit l'interface, l'embarque dans l'agent et produit les binaires dans dist/.
# Usage : scripts/build.sh            (toutes les plateformes)
#         scripts/build.sh windows/amd64
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${VERSION:-dev}"
TARGETS=("${@:-windows/amd64 linux/amd64 linux/arm64 darwin/arm64}")
read -r -a TARGETS <<< "${TARGETS[*]}"

echo "> interface"
(cd web && npm ci --silent && npm run build)

echo "> embarquement dans l'agent"
find agent/internal/webui/dist -mindepth 1 ! -name .gitkeep -exec rm -rf {} +
cp -r web/dist/. agent/internal/webui/dist/

# Icône et infos du .exe Windows (nom, description, version dans l'Explorateur) :
# tools/winres écrit un fichier .syso que « go build » ajoute tout seul au binaire Windows.
echo "> icône et infos du .exe Windows"
(cd agent && go run ./tools/winres -icons cmd/dash-agent/winres -version "$VERSION" -out cmd/dash-agent/rsrc_windows_amd64.syso)

mkdir -p dist
for target in "${TARGETS[@]}"; do
  os="${target%/*}"; arch="${target#*/}"
  out="dist/dash-safety-${os}-${arch}"
  ldflags="-s -w -X main.version=${VERSION}"
  # Windows : -H windowsgui = pas de fenêtre noire ; l'icône près de l'horloge la remplace.
  [[ "$os" == windows ]] && out="${out}.exe" && ldflags="$ldflags -H windowsgui"
  echo "> $out"
  (cd agent && CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "$ldflags" -o "../$out" ./cmd/dash-agent)
done
