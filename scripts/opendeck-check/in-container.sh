#!/bin/sh
# Runs inside the image of scripts/opendeck-check.sh.
# usage: in-container.sh <plugin id> <native binary> <companion binary>
# /package.streamDeckPlugin is the package under test.
id="$1"; bin="$2"; companion="$3"
plugins=/root/.config/opendeck/plugins
dir="$plugins/$id.sdPlugin"
log=/tmp/opendeck.log
fail() { echo "FAIL opendeck: $*"; echo "--- OpenDeck output (last lines)"; grep -v "WebKit\|WebLoaderStrategy" "$log" 2>/dev/null | tail -15 | cut -c1-220; exit 1; }

mkdir -p "$plugins" && cd "$plugins" && bsdtar -xf /package.streamDeckPlugin || fail "the package does not unpack"
[ -d "$dir" ] || fail "the package holds no $id.sdPlugin"
chmod +x "$dir/$bin" "$dir/$bin-bridge" "$dir/$companion" 2>/dev/null

export LIBGL_ALWAYS_SOFTWARE=1 WEBKIT_DISABLE_COMPOSITING_MODE=1 WEBKIT_DISABLE_DMABUF_RENDERER=1 NO_AT_BRIDGE=1
(dbus-run-session -- xvfb-run -a -s "-screen 0 1280x800x24" /opt/opendeck/usr/bin/opendeck > "$log" 2>&1 &)

# OpenDeck is up when it says which ports it listens on.
i=0
until grep -q "Using ports" "$log" 2>/dev/null; do
  i=$((i + 1)); [ "$i" -gt 60 ] && fail "OpenDeck $(cat /opt/opendeck/VERSION) did not start within 60 s"
  sleep 1
done
port="$(sed -n 's/.*Using ports \([0-9]*\) and.*/\1/p' "$log" | head -n 1)"
sleep 8

grep -qi "wine" "$log" && fail "OpenDeck went for Wine: the manifest does not give it a native binary"
grep -q "unsupported on platform" "$log" && fail "OpenDeck calls the plugin unsupported on linux"
# The native binary writes its own log when OpenDeck starts it.
[ -s "$dir/$bin.log" ] || fail "OpenDeck did not start the native binary $bin"
echo "ok   opendeck: OpenDeck $(cat /opt/opendeck/VERSION) started the native binary $bin"

registered() { grep -q "Registered plugin $id.sdPlugin" "$log"; }
if ! registered; then
  # OpenDeck can start a plugin before its own port listens. The plugin then
  # stops on a refused connection, and OpenDeck leaves it at that. Start it
  # once more with the arguments OpenDeck gives a plugin. The plugin reads the
  # port, its id and the register event; the info is what OpenDeck reports
  # about itself.
  info="{\"application\":{\"language\":\"en\",\"platform\":\"linux\",\"version\":\"7.1.0\"},\"plugin\":{\"uuid\":\"$id.sdPlugin\",\"version\":\"$(cat /opt/opendeck/VERSION)\"},\"devicePixelRatio\":0,\"devices\":[]}"
  (cd "$dir" && "./$bin" -port "$port" -pluginUUID "$id.sdPlugin" -registerEvent registerPlugin -info "$info" > /tmp/plugin-second-start.log 2>&1 &)
  echo "note opendeck: the plugin stopped on a refused connection at OpenDeck's own start, started once more"
  i=0
  until registered; do
    i=$((i + 1)); [ "$i" -gt 30 ] && fail "the plugin did not register with OpenDeck"
    sleep 1
  done
fi
echo "ok   opendeck: the plugin registered with OpenDeck"

sleep 5
for name in "$bin" "$companion"; do
  found=""
  for pid in $(pgrep -x "$name"); do
    [ "$(readlink "/proc/$pid/exe" 2>/dev/null)" = "$dir/$name" ] && found=1
  done
  [ -n "$found" ] || fail "$name from the package is not running"
  echo "ok   opendeck: $name from the package is running"
done
pgrep -fa 'wine|\.exe' | grep -v pgrep >/dev/null && fail "a Windows binary or Wine is running"
echo "ok   opendeck: no Windows binary is running"
exit 0
