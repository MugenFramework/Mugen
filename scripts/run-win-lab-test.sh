#!/usr/bin/env bash
# Tests artefacts Mugen dans la VM VirtualBox Xayah-Win11-Lab (Guest Additions + Win+R fallback).
set -euo pipefail
VM_NAME="${VM_NAME:-Xayah-Win11-Lab}"
WIN_USER="${WIN_USER:-User}"
WIN_PASS="${WIN_PASS:-XayahLab!123}"
REPO="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=lib/win-lab-guestcontrol.sh
source "$REPO/scripts/lib/win-lab-guestcontrol.sh"

VBoxManage sharedfolder add "$VM_NAME" --name Mugen --hostpath "$REPO" --automount --transient 2>/dev/null || true

STATE=$(VBoxManage showvminfo "$VM_NAME" --machinereadable | awk -F'"' '/VMState=/{print $2}')
if [[ "$STATE" != "running" ]]; then
  echo "[*] Démarrage VM..."
  VBoxManage startvm "$VM_NAME" --type headless
fi

win_lab_wait_session || true

CMD='net user '"$WIN_USER"' '"$WIN_PASS"' && net use M: \\\\vboxsvr\\Mugen /persistent:no && dir M:\\payloads\\DotnetHost\\DotnetHost.x64.dll && copy /Y M:\\payloads\\DotnetHost\\DotnetHost.x64.dll C:\\Users\\Public\\ && echo MUGEN_LAB_OK> C:\\Users\\Public\\mugen-lab-result.txt'

SHARE_OUT="${MUGEN_VM_SHARE:-$HOME/koshmare/Xayah/agent/Bin}"
RESULT_HOST="$SHARE_OUT/mugen-lab-result.txt"
cp -f "$REPO/payloads/DotnetHost/DotnetHost.x64.dll" "$SHARE_OUT/" 2>/dev/null || true

if win_lab_ensure_guestcontrol; then
  echo "[*] guestcontrol..."
  if win_lab_guest_run "$CMD"; then
    echo "[+] guestcontrol OK"
    sleep 20
  fi
else
  echo "[!] Configure d'abord guestcontrol : bash scripts/win-lab-bootstrap-guestcontrol.sh"
fi

if [[ -f "$RESULT_HOST" ]]; then
  echo "[+] Résultat hôte ($RESULT_HOST):"
  cat "$RESULT_HOST"
else
  win_lab_guest_run "type C:\\Users\\Public\\mugen-lab-result.txt" 2>/dev/null || \
    echo "[!] Pas de $RESULT_HOST - vérifie C:\\Users\\Public\\mugen-lab-result.txt dans la VM."
fi