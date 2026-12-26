# Installs Media Box for the current Windows user. No administrator rights needed.
#   powershell -ExecutionPolicy Bypass -File install.ps1 [-NoAutostart]
param([switch]$NoAutostart)
$ErrorActionPreference = 'Stop'

$dir = Join-Path $env:LOCALAPPDATA 'MediaBox'
$exe = Join-Path $dir 'MediaBox.exe'
Get-Process MediaBox -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe } | Stop-Process
New-Item -ItemType Directory -Force $dir | Out-Null
Start-Sleep -Milliseconds 500
Copy-Item (Join-Path $PSScriptRoot 'MediaBox.exe') $exe -Force

function Add-Shortcut([string]$folder) {
    $s = (New-Object -ComObject WScript.Shell).CreateShortcut((Join-Path $folder 'Media Box.lnk'))
    $s.TargetPath = $exe
    $s.WorkingDirectory = $dir
    $s.Save()
}
Add-Shortcut ([Environment]::GetFolderPath('Desktop'))
$startup = [Environment]::GetFolderPath('Startup')
if ($NoAutostart) { Remove-Item (Join-Path $startup 'Media Box.lnk') -ErrorAction SilentlyContinue }
else { Add-Shortcut $startup }

Write-Host 'Media Box is installed. Opening it now. Press F1 inside any app to come back home.'
Start-Process $exe
