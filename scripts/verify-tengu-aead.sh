#!/usr/bin/env bash
# Cross-check Tengu AEAD v2 C (Monocypher) vs teamserver golden vector.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TENGU="${ROOT}/payloads/Tengu"
BIN="${TMPDIR:-/tmp}/mugen-tengu-aead-verify"

gcc -Os -I"${TENGU}/include" \
  "${TENGU}/tools/verify_aead_golden.c" \
  "${TENGU}/src/monocypher.c" \
  -o "${BIN}"
"${BIN}"
echo "[OK] Tengu AEAD golden vector (C)"