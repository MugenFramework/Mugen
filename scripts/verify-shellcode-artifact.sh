#!/usr/bin/env bash
# Sanity-check ArtifactKit stubs (raw shellcode, expected sizes).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
KIT="$ROOT/payloads/ArtifactKit"

check() {
  local f="$1" min="$2"
  [[ -f "$f" ]] || { echo "missing: $f" >&2; exit 1; }
  local sz head
  sz=$(stat -c%s "$f")
  (( sz >= min )) || { echo "$f too small: $sz" >&2; exit 1; }
  head=$(dd if="$f" bs=2 count=1 2>/dev/null | od -An -tx1 | tr -d ' ')
  [[ "$head" != "4d5a" ]] || { echo "$f looks like PE (MZ)" >&2; exit 1; }
  echo "OK $f ($sz bytes)"
}

check "$KIT/default.x64.bin" 500
check "$KIT/mugen-inject.x64.bin" 1000
echo "[+] Artifact stubs look like raw shellcode"