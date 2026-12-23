# Runs windows.ps1 on the desktop of the logged-in user: a program started over
# ssh has no desktop, a scheduled task with an interactive logon does.
param([string]$Device, [Parameter(ValueFromRemainingArguments)][string[]]$Tests)
$d = $PSScriptRoot
[Console]::OutputEncoding = [Text.Encoding]::UTF8
Remove-Item "$d\log.txt", "$d\done.txt" -ErrorAction SilentlyContinue
$action = New-ScheduledTaskAction -Execute powershell.exe -Argument "-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File `"$d\windows.ps1`" $Device $Tests"
$who = New-ScheduledTaskPrincipal -UserId $env:USERNAME -LogonType Interactive
Register-ScheduledTask -TaskName c64u-vt -Action $action -Principal $who -Force | Out-Null
try {
  Start-ScheduledTask c64u-vt
  $end = (Get-Date).AddMinutes(4)
  do { Start-Sleep -Milliseconds 500 } while ((Get-ScheduledTask c64u-vt).State -in 'Queued', 'Running' -and (Get-Date) -lt $end)
} finally { Stop-ScheduledTask c64u-vt; Unregister-ScheduledTask c64u-vt -Confirm:$false }
if (Test-Path "$d\log.txt") { Get-Content "$d\log.txt" -Encoding UTF8 }
if (-not (Test-Path "$d\done.txt")) { 'FAIL no result: is the user logged in, with the desktop open?'; exit 1 }
exit [int](Get-Content "$d\done.txt")
