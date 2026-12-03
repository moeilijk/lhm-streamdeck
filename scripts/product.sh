# The steps of this product for the shared scripts from streamdeck-core:
# how its binaries are built, and what runs next to the DeckBridge emulator.
# Sourced after product.env by deploy-local.sh, deploy-deckbridge.sh,
# run-integration-tests.sh, check-reproducible.sh, release-binaries.sh and
# verify-release.sh. Each of those names the functions it calls.
#
# The binaries of this product are pure Go, so every build is a plain
# cross-compile.

# go with the environment the Windows executables are built in.
product_windows_go() {
  GOOS=windows GOARCH=amd64 go "$@"
}

# product_build_windows <out dir> [go build flags...]
product_build_windows() {
  local out="$1"
  shift
  product_windows_go build "$@" -o "$out/$PRODUCT_BIN.exe" "./cmd/${PRODUCT_BIN}_streamdeck_plugin" || return 1
  product_windows_go build "$@" -o "$out/$PRODUCT_BIN-bridge.exe" "./cmd/$PRODUCT_BIN-bridge" || return 1
}

# product_build_linux <out dir> [go build flags...]
product_build_linux() {
  local out="$1"
  shift
  GOOS=linux GOARCH=amd64 go build "$@" -o "$out/$PRODUCT_BIN" "./cmd/${PRODUCT_BIN}_streamdeck_plugin" || return 1
  GOOS=linux GOARCH=amd64 go build "$@" -o "$out/$PRODUCT_BIN-bridge" "./cmd/$PRODUCT_BIN-bridge" || return 1
}

# ── check-reproducible.sh ───────────────────────────────────────────────────
# The Linux binaries ship in a package of their own and must be reproducible too.
PRODUCT_REPRODUCIBLE_EXTRA=("$PRODUCT_BIN" "$PRODUCT_BIN-bridge")
product_build_reproducible_extra() {
  product_build_linux "$@"
}

# ── release-binaries.sh ─────────────────────────────────────────────────────
# What the Linux package adds to the plugin directory.
PRODUCT_LINUX_PACKAGE_BINARIES=("$PRODUCT_BIN" "$PRODUCT_BIN-bridge" "$PRODUCT_BIN-companion")

# ── verify-release.sh ───────────────────────────────────────────────────────
# product_rebuild_release <src dir> <out dir> <tag>
# The Windows binaries need no pinned environment: the toolchain comes from
# the tag's go.mod and the flags from the tag's Makefile. A release from
# before those flags cannot be rebuilt for comparison.
#
# Not covered: the Linux binaries. They link against the C library of the
# machine that builds them, so a rebuild elsewhere gives other bytes, and
# lhm-companion comes from its own repository.
product_rebuild_release() {
  local src="$1" out="$2" built="$3" flags
  flags="$(make -s -C "$src" --eval='print-flags: ; @echo $(GOBUILDFLAGS)' print-flags 2>/dev/null || true)"
  if [[ "$flags" != *-trimpath* || "$flags" != *-buildvcs=false* ]]; then
    echo "result: $built predates the reproducible build flags and cannot be rebuilt for comparison"
    return 2
  fi
  echo "  build flags of $built: $flags"
  # shellcheck disable=SC2086
  (cd "$src" && product_build_windows "$out" $flags) || return 1
}

# ── deploy-deckbridge.sh ────────────────────────────────────────────────────
# Since #77 lhm-companion is the only Linux sensor source: the plugin polls it
# over HTTP, and the emulator gets one of its own next to the daemon.
product_companion_dir="$HOME/projects/GitHub/lhm-companion"
product_companion_bin="$product_companion_dir/build/lhm-companion"
# Not 8085: with WSL in mirrored networking the emulator shares the ports of
# Windows, and an LHM that starts during a run would lose its web server port.
product_companion_port=18085
product_companion_log="/tmp/lhm-companion.log"

PRODUCT_HARNESS_PROCESSES=("$product_companion_bin")

# product_harness_build <plugin dir>
product_harness_build() {
  local out="$1"
  product_build_windows "$out"
  product_build_linux "$out"
  chmod +x "$out/$PRODUCT_BIN" "$out/$PRODUCT_BIN-bridge"
  if [[ -d "$product_companion_dir" ]]; then
    # Bundled next to the plugin binary (#77): the plugin spawns it for local
    # profiles when nothing is listening on the endpoint.
    (cd "$product_companion_dir" && GOOS=linux GOARCH=amd64 go build -o "$out/lhm-companion" ./cmd/lhm-companion)
    chmod +x "$out/lhm-companion"
    # And the one that runs next to the emulator. It gives the CPU load,
    # memory, network and disk readings that WSL has no hardware sensors for.
    echo "build: lhm-companion"
    (cd "$product_companion_dir" && go build -o "$product_companion_bin" ./cmd/lhm-companion)
  else
    echo "warn: $product_companion_dir not found — skipping companion (no sensor data on WSL)"
  fi
}

# product_harness_after_stop <plugin dir>
# Starts the companion and makes it the default source in the settings of the
# emulator, so tiles have live data on first boot. Existing profiles stay.
product_harness_after_stop() {
  local host="127.0.0.1" port="$product_companion_port"
  local settings_file="$HOME/.config/DeckBridge/settings/$PRODUCT_ID.json"
  [[ -x "$product_companion_bin" ]] || return 0

  echo "start: lhm-companion on $host:$port"
  setsid "$product_companion_bin" -port "$port" >"$product_companion_log" 2>&1 </dev/null 8>&- &
  sleep 1
  if curl -s -o /dev/null "http://$host:$port/data.json"; then
    echo "       companion serving http://$host:$port/data.json"
  else
    echo "warn: companion not reachable at http://$host:$port/data.json (check $product_companion_log)"
  fi

  echo "settings: companion source $host:$port -> default"
  mkdir -p "$(dirname "$settings_file")"
  python3 - "$settings_file" "$host" "$port" <<'PYEOF'
import json, os, sys
path, host, port = sys.argv[1], sys.argv[2], int(sys.argv[3])
data = {}
if os.path.exists(path):
    try:
        with open(path) as f:
            data = json.load(f)
    except (json.JSONDecodeError, ValueError):
        data = {}
data.setdefault("pollInterval", 1000)
profiles = data.setdefault("sourceProfiles", [])
cid = "companion_wsl"
entry = {"id": cid, "name": "lhm-companion (WSL)", "host": host, "port": port}
for p in profiles:
    if p.get("id") == cid:
        p.update(entry)
        break
else:
    profiles.append(entry)
# The plugin starts a companion for every local profile. A local profile on
# 8085 (the built-in default) would take the port of LHM on Windows.
for p in profiles:
    if p.get("host", "") in ("", "127.0.0.1", "localhost", "::1") and p.get("port", 0) in (0, 8085):
        p["port"] = port
data["defaultSourceProfileId"] = cid
with open(path, "w") as f:
    json.dump(data, f, indent=2)
PYEOF
}

# ── run-integration-tests.sh ────────────────────────────────────────────────
# The tests steer a mock sensor server on :9997 that runs next to the emulator.
product_mock_bin="/tmp/mock-sensor-server"
product_mock_pid_file="/tmp/mock-sensor-server.pid"

# Also the companion a plugin may have spawned onto the mock port.
PRODUCT_TESTS_PROCESSES=("$product_mock_bin" "$product_companion_bin")
PRODUCT_INTEGRATION_TESTS=(tests/integration/test-source-profiles.js)

# product_tests_before_deploy <repository root>
product_tests_before_deploy() {
  local root="$1" mock_up=false
  echo "── build ──"
  (
    cd "$root"
    product_build_linux "$PRODUCT_ID.sdPlugin"
    product_build_windows "$PRODUCT_ID.sdPlugin"
    go build -o "$product_mock_bin" ./cmd/mock-sensor-server
  )
  echo "build OK"

  echo "── mock sensor server ──"
  # Stop what an earlier run left behind (a stale mock, a daemon, plugin helpers)
  # so the binds below cannot fail and no test talks to an old process.
  bash "$root/scripts/stop-deckbridge.sh" "$product_mock_bin"
  "$product_mock_bin" -port 9997 >/tmp/mock-sensor-server.log 2>&1 8>&- &
  echo $! > "$product_mock_pid_file"
  echo "mock-sensor-server started (PID $(cat "$product_mock_pid_file"))"
  # verify it's up (retry: bind/startup can take a moment)
  for _ in $(seq 1 20); do
    if curl -sf http://127.0.0.1:9997/list >/dev/null 2>&1; then
      mock_up=true
      break
    fi
    sleep 0.25
  done
  if [[ "$mock_up" != "true" ]]; then
    echo "ERROR: mock-sensor-server not responding on :9997 (see /tmp/mock-sensor-server.log)"
    exit 1
  fi
  echo "mock-sensor-server: OK"
}

product_tests_cleanup() {
  if [[ -f "$product_mock_pid_file" ]]; then
    kill "$(cat "$product_mock_pid_file")" 2>/dev/null || true
    rm -f "$product_mock_pid_file"
    echo "mock-sensor-server stopped"
  fi
}
