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
if ! grep -R -q 'gno.land/r/demo' "$root/realms" "$root/README.md" "$root/.github/workflows/keeper.yml" "$root/.github/workflows/demo.yml" "$root/keeper/main.go"; then
  echo "No demo namespace placeholders found; refusing to rewrite." >&2
  exit 1
fi

# Realms and the bellhelper pure package: r/demo -> r/<address>, and the
# bellhelper import p/demo/bellhelper -> p/<address>/bellhelper.
find "$root/realms" "$root/packages" "$root/examples" -type f \( -name '*.gno' -o -name 'gnomod.toml' \) -print0 |
  xargs -0 sed -i -e "s#gno.land/r/demo#gno.land/r/$address#g" -e "s#gno.land/p/demo/bellhelper#gno.land/p/$address/bellhelper#g"
sed -i "s#gno.land/r/demo#gno.land/r/$address#g" "$root/README.md" "$root/.github/workflows/keeper.yml" "$root/.github/workflows/demo.yml"
sed -i "s#gno.land/r/g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e#gno.land/r/$address#g" "$root/README.md" "$root/keeper/main.go" "$root/.github/workflows/keeper.yml" "$root/.github/workflows/demo.yml"
sed -i "s#DEMO_ADDRESS: g1lvrf0372249rx0tp6wcx4pcekhe2pqxsry8g7e#DEMO_ADDRESS: $address#" "$root/.github/workflows/demo.yml"

echo "Configured all realm imports and deployment paths for gno.land/r/$address."
echo "Review the diff, then deploy p/bellhelper, bellringer_v4, lastorders_v5 and questtimer_v5 in that order."
