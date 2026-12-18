#!/usr/bin/env bash
# Test for scripts/verify-windows-package.py: a package for Windows with a
# Linux binary in it is refused, the same package without it is accepted.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

d="$work/com.moeilijk.lhm.sdPlugin"
mkdir -p "$d"
printf 'MZ\x90\x00pe-stub' > "$d/lhm.exe"
printf 'MZ\x90\x00pe-stub' > "$d/lhm-bridge.exe"
printf '{"Version":"9.8.7.0","CodePath":"lhm.exe"}' > "$d/manifest.json"
pkg="$work/com.moeilijk.lhm-9.8.7.streamDeckPlugin"
(cd "$work" && zip -q -r "$pkg" com.moeilijk.lhm.sdPlugin)
if ! python3 "$HERE/verify-windows-package.py" "$pkg" >/dev/null; then
  echo "test-verify-windows-package: a package with only the Windows binaries was refused" >&2
  exit 1
fi

# What the emulator leaves in the plugin directory.
printf '\x7fELF\x02\x01\x01linux-stub' > "$d/lhm"
printf '\x7fELF\x02\x01\x01linux-stub' > "$d/lhm-companion"
rm -f "$pkg"
(cd "$work" && zip -q -r "$pkg" com.moeilijk.lhm.sdPlugin)
if out=$(python3 "$HERE/verify-windows-package.py" "$pkg" 2>&1); then
  echo "test-verify-windows-package: a package with Linux binaries was accepted" >&2
  exit 1
fi
for name in lhm lhm-companion; do
  if ! grep -q "sdPlugin/$name is a Linux binary" <<<"$out"; then
    echo "test-verify-windows-package: $name is not named in: $out" >&2
    exit 1
  fi
done
echo "test-verify-windows-package: ok"
