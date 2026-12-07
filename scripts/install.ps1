#Requires -Version 5.1
<#
 Installe la tâche planifiée "PaymentNotifier" : lancement automatique à chaque
 ouverture de session de l'utilisateur courant, sans fenêtre, sans intervention.
 Usage : scripts\install.bat   (ou : powershell -ExecutionPolicy Bypass -File scripts\install.ps1)
#>
param([string]$ExePath = "")

$ErrorActionPreference = "Stop"
$TaskName = "PaymentNotifier"
$root = Split-Path -Parent $PSScriptRoot

if (-not $ExePath) { $ExePath = Join-Path $root "payment-notifier.exe" }
if (-not (Test-Path $ExePath)) {
    Write-Error "Exécutable introuvable : $ExePath. Lancez d'abord scripts\build.bat"
    exit 1
}
$ExePath = (Resolve-Path $ExePath).Path
$workDir = Split-Path -Parent $ExePath

if (-not (Test-Path (Join-Path $workDir ".env"))) {
    Write-Warning "Aucun fichier .env à côté de l'exécutable : copiez .env.example en .env et renseignez-le."
}

$user = "$env:USERDOMAIN\$env:USERNAME"
$action  = New-ScheduledTaskAction -Execute $ExePath -WorkingDirectory $workDir
$trigger = New-ScheduledTaskTrigger -AtLogOn -User $user
$trigger.Delay = "PT1M"   # laisse le temps au réseau de démarrer
$settings = New-ScheduledTaskSettingsSet `
    -StartWhenAvailable `
    -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
    -MultipleInstances IgnoreNew `
    -ExecutionTimeLimit (New-TimeSpan -Hours 1) `
    -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 5)
$principal = New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Limited

Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger $trigger `
    -Settings $settings -Principal $principal -Force `
    -Description "Rappels de paiement clients (exécuté à l'ouverture de session)" | Out-Null

Write-Host "Tâche '$TaskName' installée pour $user." -ForegroundColor Green
Write-Host "Exécutable : $ExePath"
Write-Host "Test immédiat : schtasks /Run /TN $TaskName   |   Logs : $workDir\logs\notifications.log"
