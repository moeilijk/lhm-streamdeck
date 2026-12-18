#!/usr/bin/env bash
# Test for scripts/opendeck-check.sh, on the package make release-linux just
# packed: the check passes on it, and it fails on the same package with the
# manifest of issue #74, which gives OpenDeck no native binary to start.
#
# Usage: scripts/test-opendeck-check.sh <linux package>
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1091
source "$HERE/product.env"
[[ $# -eq 1 && -f "$1" ]] || { echo "usage: scripts/test-opendeck-check.sh <linux package>" >&2; exit 2; }
package="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

# The manifest of the Windows package in the Linux package: no CodePathLin and
# no linux entry in OS.
(cd "$work" && unzip -q "$package")
python3 - "$work/$PRODUCT_ID.sdPlugin/manifest.json" <<'PY'
import json, sys
path = sys.argv[1]
manifest = json.load(open(path, encoding="utf-8"))
manifest.pop("CodePathLin", None)
manifest["OS"] = [e for e in manifest.get("OS", []) if e.get("Platform") != "linux"]
json.dump(manifest, open(path, "w", encoding="utf-8"), indent="\t")
PY
broken="$work/broken.streamDeckPlugin"
(cd "$work" && zip -q -r "$broken" "$PRODUCT_ID.sdPlugin")

if out=$(bash "$HERE/opendeck-check.sh" "$broken" 2>&1); then
  echo "test-opendeck-check: a package without a native binary in its manifest passed:" >&2
  echo "$out" >&2
  exit 1
fi
if ! grep -q "^FAIL opendeck:" <<<"$out"; then
  echo "test-opendeck-check: the check stopped for another reason than OpenDeck:" >&2
  echo "$out" >&2
  exit 1
fi
echo "test-opendeck-check: refused, $(grep -m1 '^FAIL opendeck:' <<<"$out")"

bash "$HERE/opendeck-check.sh" "$package"
echo "test-opendeck-check: ok"
