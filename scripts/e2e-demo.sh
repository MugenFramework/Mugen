#!/usr/bin/env bash
# Mugen v0.3 demo gate: automated smoke + optional full lab steps documented below.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "[*] automated smoke (teamserver tests + WS login + task path)"
"${ROOT}/scripts/e2e-smoke.sh"

echo "[*] operator reconnect semantics"
cd "${ROOT}/teamserver"
go test ./cmd/server/ -run TestDisconnectOtherOperatorSessions -count=1 -v

echo ""
echo "=== Manual lab demo (payload check-in) ==="
echo "  1. Profile: configure HTTP listener + operators in your .yaotl"
echo "  2. make ts-build && ./mugen server --profile <profile.yaotl>"
echo "  3. Start listener from client; build/run Demon or Tengu against listener URL"
echo "  4. Confirm session in client; optional: task sleep/whoami"
echo "See docs/UPGRADE-v0.3.md for DB/auth notes."
echo "[OK] e2e-demo automated section passed"