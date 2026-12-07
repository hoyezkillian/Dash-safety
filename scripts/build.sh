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

mkdir -p dist
for target in "${TARGETS[@]}"; do
  os="${target%/*}"; arch="${target#*/}"
  out="dist/dash-safety-${os}-${arch}"
  [[ "$os" == windows ]] && out="${out}.exe"
  echo "> $out"
  (cd agent && CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o "../$out" ./cmd/dash-agent)
done
