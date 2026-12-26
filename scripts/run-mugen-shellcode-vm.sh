#!/usr/bin/env bash
# VM lab: vérifie stubs rebuild + optionnellement agent Xayah (C2 lab).
set -euo pipefail
REPO="$(cd "$(dirname "$0")/.." && pwd)"
SHARE="${MUGEN_VM_SHARE:-$HOME/koshmare/Xayah/agent/Bin}"

bash "$REPO/scripts/rebuild-loader-stubs.sh"
bash "$REPO/scripts/verify-shellcode-artifact.sh"
cp -f "$REPO/payloads/ArtifactKit/default.x64.bin" "$REPO/payloads/ArtifactKit/mugen-inject.x64.bin" "$SHARE/" 2>/dev/null || true

if [[ -x "$HOME/koshmare/Xayah/scripts/run-vm-agent-test.sh" ]]; then
  echo "[*] Lancement run-vm-agent-test.sh (shellcode Xayah + C2 lab)..."
  bash "$HOME/koshmare/Xayah/scripts/run-vm-agent-test.sh" || echo "[!] E2E agent échoué - vérifie teamserver :40056 et VM."
else
  echo "[*] Pas de run-vm-agent-test.sh - lab stubs seulement."
  bash "$REPO/scripts/run-win-lab-test.sh" 2>/dev/null || true
fi