#!/usr/bin/env bash
# Mugen v0.3 demo gate: automated smoke + optional full lab steps documented below.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "[*] automated gate: scripts/e2e-smoke.sh (same as CI teamserver-test workflow)"
"${ROOT}/scripts/e2e-smoke.sh"

echo ""
echo "=== Automated (CI / make e2e-demo) ==="
echo "  - make ts-test"
echo "  - operator WS login + task DB (cmd/server)"
echo "  - Demon GET_JOB + INIT PSK wire (handlers)"
echo "  - Tengu INIT HTTP + PSK + encrypted response (handlers)"
echo "  - Tengu/Demon AEAD golden vectors (scripts/verify-*-aead.sh)"
echo ""
echo "=== Manual lab demo (real payload binary) ==="
echo "  1. Profile: configure HTTP listener + operators in your .yaotl"
echo "  2. make ts-build && ./mugen server --profile <profile.yaotl>"
echo "  3. Start listener from client; build/run Demon or Tengu against listener URL"
echo "  4. Confirm session in client; optional: task sleep/whoami"
echo "See docs/UPGRADE-v0.3.md for DB/auth notes."
echo "[OK] e2e-demo automated section passed"