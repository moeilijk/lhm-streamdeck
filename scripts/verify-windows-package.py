#!/usr/bin/env python3
"""Release gate for the packed Windows .streamDeckPlugin artifact.

The package for Windows holds the two Windows binaries and nothing built for
another system. The emulator used by `make verify` builds the Linux binaries
into the plugin directory, and `streamdeck pack` packs whatever is there: the
first 3.0.0 package was 54.7 MB, with lhm, lhm-bridge and lhm-companion for
Linux in it, where 2.1.1 was 22 MB.

The artifact filename carries the release version (issue #78), matching the
manifest Version inside the package.

Usage: verify-windows-package.py <path/to/com.moeilijk.lhm-X.Y.Z.streamDeckPlugin>
"""
import json
import os
import re
import sys
import zipfile

PLUGIN_DIR = "com.moeilijk.lhm.sdPlugin/"
FILENAME_RE = re.compile(r"^com\.moeilijk\.lhm-(\d+\.\d+\.\d+)\.streamDeckPlugin$")


def verify(path):
    errors = []
    with zipfile.ZipFile(path) as z:
        try:
            manifest = json.loads(z.read(PLUGIN_DIR + "manifest.json"))
        except KeyError:
            return [f"{PLUGIN_DIR}manifest.json missing from package"]

        for info in z.infolist():
            if info.is_dir():
                continue
            with z.open(info) as f:
                if f.read(4) == b"\x7fELF":
                    errors.append(f"{info.filename} is a Linux binary ({info.file_size} bytes)")

        for binary in ("lhm.exe", "lhm-bridge.exe"):
            try:
                with z.open(PLUGIN_DIR + binary) as f:
                    if f.read(2) != b"MZ":
                        errors.append(f"packaged {binary!r} is not a Windows binary")
            except KeyError:
                errors.append(f"binary {binary!r} missing from package")

        if "CodePathLin" in manifest:
            errors.append("the manifest names a CodePathLin: this is the manifest of the Linux package")

        name_match = FILENAME_RE.match(os.path.basename(path))
        if not name_match:
            errors.append(f"artifact filename {os.path.basename(path)!r} does not match com.moeilijk.lhm-X.Y.Z.streamDeckPlugin")
        else:
            manifest_v3 = ".".join(manifest.get("Version", "").split(".")[:3])
            if name_match.group(1) != manifest_v3:
                errors.append(f"filename version {name_match.group(1)} != manifest version {manifest_v3}")
    return errors


def main():
    if len(sys.argv) != 2:
        print(__doc__, file=sys.stderr)
        return 2
    errors = verify(sys.argv[1])
    if errors:
        print(f"verify-windows-package: FAILED for {sys.argv[1]}", file=sys.stderr)
        for e in errors:
            print(f"  - {e}", file=sys.stderr)
        return 1
    print(f"verify-windows-package: ok ({sys.argv[1]})")
    return 0


if __name__ == "__main__":
    sys.exit(main())
