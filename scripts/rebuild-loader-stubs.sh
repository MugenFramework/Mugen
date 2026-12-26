#!/usr/bin/env bash
# Rebuild PIC stage-0 + DllLdr inject stubs and refresh ArtifactKit copies (mingw + python3).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
KIT="$ROOT/payloads/ArtifactKit"

for bin in x86_64-w64-mingw32-gcc python3; do
  command -v "$bin" >/dev/null || { echo "missing: $bin" >&2; exit 1; }
done

cd "$ROOT/payloads/Shellcode"
make x64
make x86

cd "$ROOT/payloads/DllLdr"
make x64

cp -f "$ROOT/payloads/Shellcode.x64.bin" "$KIT/default.x64.bin"
cp -f "$ROOT/payloads/Shellcode.x86.bin" "$KIT/default.x86.bin"
cp -f "$ROOT/payloads/DllLdr.x64.bin" "$KIT/mugen-inject.x64.bin"

echo "[+] Stubs:"
ls -la "$KIT/default.x64.bin" "$KIT/default.x86.bin" "$KIT/mugen-inject.x64.bin" \
  "$ROOT/payloads/Shellcode.x64.bin" "$ROOT/payloads/DllLdr.x64.bin"