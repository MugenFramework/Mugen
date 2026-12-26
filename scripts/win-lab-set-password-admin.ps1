# Une fois : Win+R → powershell -ep bypass -f X:/win-lab-set-password-admin.ps1
$User = 'User'
$Pass = 'XayahLab!123'
$ShareMarker = 'X:\mugen-guestcontrol-ready.txt'
$LocalMarker = 'C:\Users\Public\mugen-guestcontrol-ready.txt'

$admin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).
    IsInRole([Security.Principal.WindowsBuiltinRole]::Administrator)
if (-not $admin) {
    net use X: \\vboxsvr\xayah /persistent:no 2>$null
    Start-Process powershell.exe -Verb RunAs -ArgumentList @(
        '-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', $MyInvocation.MyCommand.Path
    ) -Wait
    exit $LASTEXITCODE
}

net user $User $Pass
if ($LASTEXITCODE -ne 0) { exit 1 }
net user $User /expires:never | Out-Null
'ok' | Set-Content -Path $LocalMarker -NoNewline
try { 'ok' | Set-Content -Path $ShareMarker -NoNewline } catch {}
Write-Host "[+] guestcontrol pret ($User)"
exit 0