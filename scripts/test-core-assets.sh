#!/usr/bin/env bash
# core-assets.sh takes the shared files from a Go module, which carries no
# file modes. A script that other scripts start by its path (av-check.sh runs
# defender-scan.sh that way) must still come out executable, also when it is
# put in place anew, as in a fresh clone.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

probe="scripts/defender-scan.sh"
[[ -f "$probe" ]] || { echo "test-core-assets: $probe is not there" >&2; exit 1; }
rm -f "$probe"
bash scripts/core-assets.sh >/dev/null

status=0
begin="# >>> streamdeck-core (scripts/core-assets.sh)"
end="# <<< streamdeck-core"
while IFS= read -r file; do
  [[ -f "$file" ]] || { echo "test-core-assets: $file is missing after core-assets.sh" >&2; status=1; continue; }
  if [[ "$(head -c 2 "$file" | tr -d '\0')" == "#!" && ! -x "$file" ]]; then
    echo "test-core-assets: $file starts with #! but is not executable" >&2
    status=1
  fi
done < <(awk -v b="$begin" -v e="$end" '$0 == e { on = 0 } on { print substr($0, 2) } $0 == b { on = 1 }' .gitignore)
[[ -x "$probe" ]] || { echo "test-core-assets: $probe was put back without its execute bit" >&2; status=1; }
[[ "$status" == "0" ]] && echo "test-core-assets: ok"
exit $status
