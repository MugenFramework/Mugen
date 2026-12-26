@echo off
REM Exécuter une fois : clic droit ^> Exécuter en tant qu'administrateur
REM (ou Win+X ^> Terminal (Admin) puis glisser ce fichier depuis \\vboxsvr\xayah)
setlocal
set LAB_USER=User
set LAB_PASS=XayahLab!123

net user %LAB_USER% %LAB_PASS%
if errorlevel 1 (
  echo ECHEC net user - lancer en administrateur.
  exit /b 1
)
net user %LAB_USER% /expires:never
echo ok> C:\Users\Public\mugen-guestcontrol-ready.txt
echo ok> X:\mugen-guestcontrol-ready.txt 2>nul
echo [+] Mot de passe lab defini pour %LAB_USER%. guestcontrol pret.
exit /b 0