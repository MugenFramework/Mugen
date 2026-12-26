# shellcheck shell=bash
# Bibliothèque VirtualBox guestcontrol pour Xayah-Win11-Lab.
# Usage: source "$(dirname "$0")/lib/win-lab-guestcontrol.sh"
# Variables: VM_NAME, WIN_USER, WIN_PASS, WIN_PASS_FILE, REPO (optionnel)

: "${VM_NAME:=Xayah-Win11-Lab}"
: "${WIN_USER:=User}"
: "${WIN_PASS:=XayahLab!123}"
: "${WIN_PASS_FILE:=${MUGEN_WIN_LAB_PASS_FILE:-$HOME/.config/mugen/win-lab-pass.txt}}"

_win_lab_pass_args() {
  if [[ -f "$WIN_PASS_FILE" ]]; then
    printf '%s\n' --passwordfile "$WIN_PASS_FILE"
  else
    printf '%s\n' --password "$WIN_PASS"
  fi
}

win_lab_wait_session() {
  local i LOGGED GA
  echo "[*] Attente session Windows + Guest Additions..."
  for i in $(seq 1 90); do
    LOGGED=$(VBoxManage guestproperty get "$VM_NAME" "/VirtualBox/GuestInfo/OS/LoggedInUsers" 2>/dev/null | awk -F': ' '/Value/{print $2}')
    GA=$(VBoxManage guestproperty get "$VM_NAME" "/VirtualBox/GuestAdd/Version" 2>/dev/null | awk -F': ' '/Value/{print $2}')
    if [[ "${LOGGED:-0}" != "0" && -n "${GA:-}" ]]; then
      echo "[+] Session OK (LoggedInUsers=$LOGGED, GA=$GA)"
      return 0
    fi
    sleep 3
  done
  echo "[!] Timeout session invité" >&2
  return 1
}

# Exécute une commande cmd.exe /c dans l'invité (attend stdout/stderr si supporté).
win_lab_guest_run() {
  local cmd="$1"
  local -a pass
  mapfile -t pass < <(_win_lab_pass_args)
  # shellcheck disable=SC2068
  VBoxManage guestcontrol "$VM_NAME" run \
    --username "$WIN_USER" "${pass[@]}" \
    --exe "C:\\Windows\\System32\\cmd.exe" \
    --timeout "${WIN_LAB_GC_TIMEOUT:-180000}" \
    --wait-stdout --wait-stderr \
    --ignore-orphaned-processes \
    -- cmd.exe /c "$cmd"
}

# Vérifie que guestcontrol fonctionne (mot de passe Windows défini).
win_lab_guestcontrol_ok() {
  win_lab_guest_run "whoami & echo MUGEN_GC_OK" 2>&1 | grep -q MUGEN_GC_OK
}

# Mot de passe persistant + fichier hôte pour --passwordfile.
win_lab_save_pass_file() {
  mkdir -p "$(dirname "$WIN_PASS_FILE")"
  printf '%s' "$WIN_PASS" >"$WIN_PASS_FILE"
  chmod 600 "$WIN_PASS_FILE"
}

# Une fois: cmd admin (UAC) pour définir le MDP + marqueur dans l'invité.
win_lab_bootstrap_password_gui() {
  local REPO_ROOT="${REPO:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
  local SHARE_HOST="${MUGEN_VM_SHARE:-$HOME/koshmare/Xayah/agent/Bin}"

  if [[ -z "${DISPLAY:-}" ]] || ! command -v xdotool >/dev/null; then
    echo "[!] Bootstrap GUI nécessite DISPLAY=:0 et xdotool." >&2
    return 1
  fi

  echo "[*] Bootstrap MDP lab (UAC unique) via xdotool..."
  VBoxManage startvm "$VM_NAME" --type separate 2>/dev/null || true
  sleep 4

  local W
  W=$(xdotool search --name "${VM_NAME}.*VirtualBox" 2>/dev/null | head -1)
  [[ -z "$W" ]] && W=$(xdotool search --name "${VM_NAME}" 2>/dev/null | head -1)
  if [[ -z "$W" ]]; then
    echo "[!] Fenêtre VirtualBox introuvable." >&2
    return 1
  fi

  xdotool windowactivate --sync "$W"
  xdotool mousemove --window "$W" 640 400 click 1
  sleep 0.4
  xdotool key --clearmodifiers Escape
  sleep 0.3

  cp -f "${REPO_ROOT}/scripts/win-lab-set-password-admin."{bat,ps1} \
    "${REPO_ROOT}/scripts/win-lab-set-password-elevate.cmd" \
    "$SHARE_HOST/" 2>/dev/null || true
  rm -f "$SHARE_HOST/mugen-guestcontrol-ready.txt"

  # Ligne Win+R : voir scripts/win-lab-bootstrap-run.txt (slashes /, pas de &).
  xdotool key --clearmodifiers super+r
  sleep 1.5
  VBoxManage controlvm "$VM_NAME" keyboardputfile "${REPO_ROOT}/scripts/win-lab-bootstrap-run.txt"
  sleep 0.2
  VBoxManage controlvm "$VM_NAME" keyboardputscancode 1c 9c
  sleep 4
  # UAC : Tab jusqu'au bouton Oui/Yes puis Entrée (souvent 1–3 Tab).
  for _ in 1 2 3; do xdotool key Tab; sleep 0.15; done
  xdotool key Return
  sleep 12

  if [[ -f "$SHARE_HOST/mugen-guestcontrol-ready.txt" ]] && grep -q ok "$SHARE_HOST/mugen-guestcontrol-ready.txt"; then
    echo "[+] Marqueur hôte share OK"
  else
    echo "[!] Marqueur share absent — vérifie UAC / X: dans la VM." >&2
    VBoxManage controlvm "$VM_NAME" screenshotpng /tmp/mugen-gc-bootstrap-fail.png 2>/dev/null || true
    return 1
  fi

  win_lab_save_pass_file
  win_lab_guestcontrol_ok
}

# Point d'entrée: garantit guestcontrol utilisable (sans xdotool si déjà prêt).
win_lab_ensure_guestcontrol() {
  local host_marker="${MUGEN_GC_HOST_MARKER:-$HOME/.config/mugen/win-lab-guestcontrol.ok}"

  if [[ -f "$host_marker" ]] && win_lab_guestcontrol_ok; then
    echo "[+] guestcontrol OK (marqueur hôte)"
    return 0
  fi

  if win_lab_guestcontrol_ok; then
    win_lab_save_pass_file
    mkdir -p "$(dirname "$host_marker")"
    date -Iseconds >"$host_marker"
    echo "[+] guestcontrol OK"
    return 0
  fi

  echo "[*] guestcontrol indisponible — bootstrap MDP..."
  if win_lab_bootstrap_password_gui; then
    mkdir -p "$(dirname "$host_marker")"
    date -Iseconds >"$host_marker"
    echo "[+] guestcontrol activé (mot de passe persistant)"
    return 0
  fi

  cat >&2 <<EOF
[!] Bootstrap auto échoué — une fois manuellement dans la VM (30 s) :
    1. Win+R, coller la ligne de scripts/win-lab-bootstrap-run.txt
    2. Valider UAC « Oui »
    3. Relancer : bash scripts/win-lab-bootstrap-guestcontrol.sh
   (scripts sur partage X: = win-lab-set-password-admin.ps1)
EOF
  return 1
}