@echo off
rem Compile payment-notifier.exe (Windows, sans fenetre de console)
cd /d "%~dp0.."
go mod tidy || exit /b 1
go test ./... || exit /b 1
set GOOS=windows
set GOARCH=amd64
go build -ldflags "-H=windowsgui -s -w" -o payment-notifier.exe . || exit /b 1
rem Version console pour les tests manuels (affiche les logs a l'ecran)
go build -o payment-notifier-console.exe . || exit /b 1
echo OK : payment-notifier.exe et payment-notifier-console.exe
pause
