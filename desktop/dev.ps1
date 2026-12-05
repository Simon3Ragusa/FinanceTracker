# Avvia l'app in modalità sviluppo SUI DATI FINTI, mai su quelli veri.
# Lavora su una COPIA di devdata/ in %TEMP%, rifatta a ogni avvio: le prove non sporcano devdata
# (che serve ai test). Con -Vuoto parte da una cartella vuota, per provare la configurazione iniziale.
# Anteprima anche nel browser: http://localhost:34115
param([switch]$Vuoto)
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User') + ";$env:USERPROFILE\go\bin"
$copia = Join-Path $env:TEMP 'FinanceTracker-dev'
if (Test-Path $copia) { Remove-Item $copia -Recurse -Force }
New-Item -ItemType Directory $copia | Out-Null
if (-not $Vuoto) { Copy-Item "$PSScriptRoot\..\devdata\*" $copia -Recurse }
$env:FINANCETRACKER_HOME = $copia
Write-Host "Dati finti in $copia"
Set-Location $PSScriptRoot
wails dev -browser=false
