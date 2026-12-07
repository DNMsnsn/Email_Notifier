$TaskName = "PaymentNotifier"
if (Get-ScheduledTask -TaskName $TaskName -ErrorAction SilentlyContinue) {
    Unregister-ScheduledTask -TaskName $TaskName -Confirm:$false
    Write-Host "Tâche '$TaskName' supprimée." -ForegroundColor Green
} else {
    Write-Host "La tâche '$TaskName' n'existe pas."
}
