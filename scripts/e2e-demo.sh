#!/usr/bin/env bash
# Mugen v0.3 demo gate: automated smoke + optional full lab steps documented below.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "[*] automated smoke (teamserver tests + WS login + reconnect + task path)"
"${ROOT}/scripts/e2e-smoke.sh"

echo ""
echo "=== Automated (CI/smoke) ==="
echo "  Tengu INIT + Demon GET_JOB paths: scripts/e2e-smoke.sh (handlers integration tests)"
echo ""
echo "=== Manual lab demo (real payload binary) ==="
echo "  1. Profile: configure HTTP listener + operators in your .yaotl"
echo "  2. make ts-build && ./mugen server --profile <profile.yaotl>"
echo "  3. Start listener from client; build/run Demon or Tengu against listener URL"
echo "  4. Confirm session in client; optional: task sleep/whoami"
echo "See docs/UPGRADE-v0.3.md for DB/auth notes."
echo "[OK] e2e-demo automated section passed"