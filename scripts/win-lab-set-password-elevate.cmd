@echo off
REM Lance le .bat lab en admin (une invite UAC).
net use X: \\vboxsvr\xayah /persistent:no 2>nul
powershell.exe -NoProfile -ExecutionPolicy Bypass -Command "Start-Process -FilePath 'X:\win-lab-set-password-admin.bat' -Verb RunAs -Wait"