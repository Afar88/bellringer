#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: bash scripts/configure-namespace.sh g1<your-wallet-address>" >&2
  exit 2
fi

address="$1"
if [[ ! "$address" =~ ^g1[a-z0-9]{30,}$ ]]; then
  echo "Expected a Gno address beginning with g1 (not a username namespace)." >&2
  exit 2
fi

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if ! grep -R -q 'gno.land/r/demo' "$root/realms" "$root/README.md" "$root/.github/workflows/keeper.yml"; then
  echo "No demo namespace placeholders found; refusing to rewrite." >&2
  exit 1
fi

find "$root/realms" -type f \( -name '*.gno' -o -name 'gnomod.toml' \) -print0 |
  xargs -0 sed -i "s#gno.land/r/demo#gno.land/r/$address#g"
sed -i "s#gno.land/r/demo#gno.land/r/$address#g" "$root/README.md" "$root/.github/workflows/keeper.yml"

echo "Configured all realm imports and deployment paths for gno.land/r/$address."
echo "Review the diff and deploy Bellringer before its two importing realms."
