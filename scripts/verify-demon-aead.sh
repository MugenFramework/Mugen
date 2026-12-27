#!/usr/bin/env bash
# Cross-check Demon AEAD v2 C (Monocypher) vs the same golden vector as teamserver/Tengu.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEMON="${ROOT}/payloads/Demon"
BIN="${TMPDIR:-/tmp}/mugen-demon-aead-verify"

gcc -Os -I"${DEMON}/include" \
  "${DEMON}/tools/verify_aead_golden.c" \
  "${DEMON}/src/crypt/monocypher.c" \
  -o "${BIN}"
"${BIN}"
echo "[OK] Demon AEAD golden vector (C)"