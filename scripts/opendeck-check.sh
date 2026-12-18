#!/usr/bin/env bash
# Release gate for the Linux package: OpenDeck itself loads it.
#
# The emulator the tests run in is our own. Issue #74 showed that a package
# can pass there and still not work in OpenDeck, so make release-linux loads
# the package it just packed into the newest release of OpenDeck, in a
# container, and stops when OpenDeck does not start the native binary, when
# the plugin does not register, or when the bundled companion does not run.
#
# Usage: scripts/opendeck-check.sh <path/to/PRODUCT_ID-linux-X.Y.Z.streamDeckPlugin>
#
# Environment:
#   OPENDECK_VERSION=2.14.3   test against this release instead of the newest
#   OPENDECK_ENGINE=docker    container engine (docker or podman)
#
# The image is built on first use for a version of OpenDeck and kept. It needs
# docker or podman, and the network for the build.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1091
source "$HERE/product.env"
fail() { echo "opendeck-check: $*" >&2; exit 2; }

[[ $# -eq 1 && -f "$1" ]] || fail "usage: scripts/opendeck-check.sh <linux package>"
package="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
engine="${OPENDECK_ENGINE:-docker}"
command -v "$engine" >/dev/null || fail "$engine is not installed: the package cannot be loaded into OpenDeck"

version="${OPENDECK_VERSION:-}"
if [[ -z "$version" ]]; then
  # The redirect of /releases/latest names the newest release, without the API.
  latest="$(curl -fsSL -o /dev/null -w '%{url_effective}' https://github.com/nekename/OpenDeck/releases/latest)" ||
    fail "cannot read the newest release of OpenDeck"
  version="${latest##*/v}"
fi
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || fail "cannot read the newest release of OpenDeck (got '$version')"

image="opendeck-check:$version"
if ! "$engine" image inspect "$image" >/dev/null 2>&1; then
  echo "opendeck-check: building $image"
  "$engine" build --build-arg "OPENDECK_VERSION=$version" -t "$image" "$HERE/opendeck-check" ||
    fail "the image for OpenDeck $version does not build"
fi

echo "opendeck-check: $(basename "$package") in OpenDeck $version"
"$engine" run --rm -v "$package:/package.streamDeckPlugin:ro" "$image" \
  "$PRODUCT_ID" "$PRODUCT_BIN" "$PRODUCT_BIN-companion"
