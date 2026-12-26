#!/usr/bin/env bash
# Définit le mot de passe lab Windows une fois → guestcontrol sans xdotool ensuite.
set -euo pipefail
REPO="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=lib/win-lab-guestcontrol.sh
source "$REPO/scripts/lib/win-lab-guestcontrol.sh"

STATE=$(VBoxManage showvminfo "$VM_NAME" --machinereadable | awk -F'"' '/VMState=/{print $2}')
if [[ "$STATE" != "running" ]]; then
  VBoxManage startvm "$VM_NAME" --type headless
fi

win_lab_wait_session
win_lab_ensure_guestcontrol
echo "[+] Test:"
win_lab_guest_run 'whoami & echo MUGEN_GC_READY & type C:\Users\Public\mugen-guestcontrol-ready.txt 2>nul'