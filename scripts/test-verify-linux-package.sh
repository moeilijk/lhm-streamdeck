#!/usr/bin/env bash
# Test for scripts/verify-linux-package.py: a package for Linux with a Windows
# binary in it is refused, the same package without it is accepted.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

d="$work/com.moeilijk.lhm.sdPlugin"
mkdir -p "$d"
for name in lhm lhm-bridge lhm-companion; do
  printf '\x7fELF\x02\x01\x01linux-stub' > "$d/$name"
done
printf '{"Version":"9.8.7.0","CodePath":"lhm.exe","CodePathLin":"lhm","OS":[{"Platform":"windows","MinimumVersion":"10"},{"Platform":"linux","MinimumVersion":"0"}]}' > "$d/manifest.json"
pkg="$work/com.moeilijk.lhm-linux-9.8.7.streamDeckPlugin"
(cd "$work" && zip -q -r "$pkg" com.moeilijk.lhm.sdPlugin)
if ! python3 "$HERE/verify-linux-package.py" "$pkg" >/dev/null; then
  echo "test-verify-linux-package: a package with only the Linux binaries was refused" >&2
  exit 1
fi

# What a build for Windows leaves in the plugin directory.
printf 'MZ\x90\x00pe-stub' > "$d/lhm.exe"
printf 'MZ\x90\x00pe-stub' > "$d/lhm-bridge.exe"
(cd "$work" && zip -q -r "$pkg.new" com.moeilijk.lhm.sdPlugin && mv "$pkg.new" "$pkg")
if out=$(python3 "$HERE/verify-linux-package.py" "$pkg" 2>&1); then
  echo "test-verify-linux-package: a package with Windows binaries was accepted" >&2
  exit 1
fi
for name in lhm.exe lhm-bridge.exe; do
  if ! grep -q "sdPlugin/$name is a Windows binary" <<<"$out"; then
    echo "test-verify-linux-package: $name is not named in: $out" >&2
    exit 1
  fi
done
echo "test-verify-linux-package: ok"
