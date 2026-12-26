# Removes Media Box. Your settings stay in %APPDATA%\mediabox.
$ErrorActionPreference = 'Stop'
$dir = Join-Path $env:LOCALAPPDATA 'MediaBox'
$exe = Join-Path $dir 'MediaBox.exe'
Get-Process MediaBox -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe } | Stop-Process
Start-Sleep -Milliseconds 500
foreach ($f in 'Desktop', 'Startup') {
    Remove-Item (Join-Path ([Environment]::GetFolderPath($f)) 'Media Box.lnk') -ErrorAction SilentlyContinue
}
Remove-Item $exe -ErrorAction SilentlyContinue
Write-Host 'Media Box is removed.'
