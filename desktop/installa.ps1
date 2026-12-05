# Compila l'app e la installa per l'uso di tutti i giorni, in %LOCALAPPDATA%\Programs\FinanceTracker,
# con il collegamento sul Desktop. I dati non vengono toccati (stanno in %APPDATA%\FinanceTracker).
#   .\installa.ps1              app con finestra  -> collegamento «FinanceTracker»
#   .\installa.ps1 -Browser     anche la versione browser -> collegamento «FinanceTracker (browser)»
#   .\installa.ps1 -SenzaBuild  installa quello che è già compilato
# Le due versioni usano gli stessi dati: si apre una alla volta (la seconda avvisa e non parte).
param([switch]$Browser, [switch]$SenzaBuild)
$ErrorActionPreference = 'Stop'
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User') + ";$env:USERPROFILE\go\bin"
Set-Location $PSScriptRoot

if (-not $SenzaBuild) {
    wails build -clean -trimpath -ldflags "-s -w"   # compila anche il frontend
    if ($LASTEXITCODE -ne 0) { throw 'Compilazione non riuscita' }
    if ($Browser) {
        go build -tags web -trimpath -ldflags "-s -w" -o build\bin\FinanceTracker-server.exe .
        if ($LASTEXITCODE -ne 0) { throw 'Compilazione della versione browser non riuscita' }
    }
}

$cartella = Join-Path $env:LOCALAPPDATA 'Programs\FinanceTracker'
New-Item -ItemType Directory -Force $cartella | Out-Null
$desktop = [Environment]::GetFolderPath('Desktop')
$sh = New-Object -ComObject WScript.Shell

function Installa-Programma([string]$nome, [string]$collegamento, [string]$descrizione) {
    $sorgente = Join-Path $PSScriptRoot "build\bin\$nome"
    if (-not (Test-Path $sorgente)) { throw "Manca ${sorgente}: compila prima (senza -SenzaBuild)" }
    $dest = Join-Path $cartella $nome
    try { Copy-Item $sorgente $dest -Force }
    catch { throw "Non riesco a sostituire ${dest}: chiudi FinanceTracker e riprova." }
    $lnk = Join-Path $desktop $collegamento
    $c = $sh.CreateShortcut($lnk)
    $c.TargetPath = $dest
    $c.Arguments = ''
    $c.WorkingDirectory = $cartella
    $c.IconLocation = "$(Join-Path $cartella 'FinanceTracker.exe'),0"
    $c.Description = $descrizione
    $c.Save()
    Write-Host "Installato: $dest  ->  $lnk"
}

Installa-Programma 'FinanceTracker.exe' 'FinanceTracker.lnk' 'FinanceTracker'
if ($Browser) {
    Installa-Programma 'FinanceTracker-server.exe' 'FinanceTracker (browser).lnk' 'FinanceTracker nel browser (lascia aperta la finestra nera)'
}
