#!/usr/bin/env bash
# Mugen v0.3 smoke: teamserver unit tests + operator WebSocket login integration test.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "[*] teamserver tests (excluding pkg/profile/yaotl)"
make ts-test

echo "[*] operator WebSocket login E2E (in-process)"
cd teamserver
go test ./cmd/server/ -run 'TestOperatorWebSocketLogin_e2e|TestOperatorWebSocketLogin_teamserverTLSInSuccess|TestTeamserverTaskLifecycle|TestDisconnectOtherOperatorSessions' -count=1 -v

echo "[*] agent HTTP task dequeue (Demon GET_JOB)"
go test ./pkg/handlers/ -run 'TestDemonHTTPGetJob|TestDemonHTTP_AEADv2GetJob|TestDemonHTTP_InitPSKBody_opens' -count=1 -v

echo "[*] Tengu INIT check-in over HTTP listener (in-process)"
go test ./pkg/handlers/ -run 'TestHTTPTenguInit_checkIn|TestTenguHTTP_InitRegistersAgent|TestTenguHTTP_InitPSKBody|TestTenguHTTP_InitEncryptedResponse' -count=1 -v

echo "[*] operator auth package"
go test ./pkg/auth/ -count=1

echo "[*] Tengu AEAD v2 golden vector (C / Monocypher)"
"${ROOT}/scripts/verify-tengu-aead.sh"

echo "[*] Demon AEAD v2 golden vector (C / Monocypher)"
"${ROOT}/scripts/verify-demon-aead.sh"

echo "[OK] e2e-smoke passed"