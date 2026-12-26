#!/usr/bin/env bash
# Install the bundled UTS/UVue language server dependencies, then build Huncrow.
# Usage: bash scripts/build-utsuvue.sh [-platform darwin/arm64]
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
bundle="$root/resources/utsuvue"

if ! command -v node >/dev/null 2>&1; then
  echo "Node.js >= 18 is required to bundle the UTS/UVue language server." >&2
  exit 1
fi
if [ ! -f "$bundle/node_modules/typescript/lib/typescript.js" ] || [ ! -d "$bundle/node_modules/prettier" ]; then
  echo "==> Installing bundled UTS/UVue language server dependencies..."
  (cd "$bundle" && npm install --omit=dev --no-audit --no-fund)
fi

echo "==> Building Huncrow with built-in UTS/UVue support..."
(cd "$root" && go tool mygo build "$@")
