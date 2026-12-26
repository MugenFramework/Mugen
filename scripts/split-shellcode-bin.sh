#!/usr/bin/env bash
# Split combined Demon shellcode (stub || PE core) using known stub size.
set -euo pipefail
if [[ $# -lt 3 ]]; then
  echo "Usage: $0 <combined.bin> <stub_bytes> <out_prefix>" >&2
  echo "  Example: $0 demon.bin 1536 ./out/demon" >&2
  exit 1
fi
COMBINED="$1"
STUB_LEN="$2"
PREFIX="$3"
TOTAL=$(stat -c%s "$COMBINED")
CORE_LEN=$((TOTAL - STUB_LEN))
if (( CORE_LEN < 64 )); then
  echo "combined file too small for stub length $STUB_LEN" >&2
  exit 1
fi
dd if="$COMBINED" of="${PREFIX}.stub.bin" bs="$STUB_LEN" count=1 status=none
dd if="$COMBINED" of="${PREFIX}.core.pe" bs=1 skip="$STUB_LEN" status=none
printf 'stub=%s core=%s total=%s pe_offset=%s\n' "$STUB_LEN" "$CORE_LEN" "$TOTAL" "$STUB_LEN" > "${PREFIX}.layout.txt"
echo "[+] ${PREFIX}.stub.bin ${PREFIX}.core.pe ${PREFIX}.layout.txt"