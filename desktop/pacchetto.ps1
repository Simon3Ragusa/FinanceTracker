# Crea dist\FinanceTracker-mac.zip per Mac (istruzioni: mac\LEGGIMI.md). Contiene:
# - la versione browser già compilata (chip Apple e Intel): sul Mac non serve installare niente;
# - i sorgenti (dall'ultimo commit) per compilare sul Mac l'app con la finestra.
# Solo programma e codice: nessun dato tuo, nessuna sessione Telegram.
$ErrorActionPreference = 'Stop'
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
Set-Location $PSScriptRoot

npm --prefix frontend run build
if ($LASTEXITCODE -ne 0) { throw 'Build del frontend non riuscita' }

$radice = Resolve-Path "$PSScriptRoot\.."
$cartella = Join-Path $radice 'dist\FinanceTracker'
if (Test-Path $cartella) { Remove-Item $cartella -Recurse -Force }
New-Item -ItemType Directory -Force $cartella | Out-Null

$env:GOOS = 'darwin'; $env:CGO_ENABLED = '0'
try {
    foreach ($a in @(@{ arch = 'arm64'; nome = 'arm64' }, @{ arch = 'amd64'; nome = 'intel' })) {
        $env:GOARCH = $a.arch
        go build -tags web -trimpath -ldflags '-s -w' -o (Join-Path $cartella "FinanceTracker-server-$($a.nome)") .
        if ($LASTEXITCODE -ne 0) { throw "Compilazione per Mac $($a.nome) non riuscita" }
    }
} finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
}
Copy-Item mac\installa.sh, mac\LEGGIMI.md $cartella

# sorgenti per l'app con finestra (fine riga Unix: lo script gira sul Mac)
if (git -C $radice status --porcelain desktop) { Write-Warning 'Modifiche non committate in desktop/: nei sorgenti dello zip non ci sono.' }
$tmp = Join-Path $radice 'dist\sorgenti.zip'
git -C $radice -c core.autocrlf=false archive --format=zip --prefix=sorgenti/ -o $tmp HEAD:desktop
if ($LASTEXITCODE -ne 0) { throw 'git archive non riuscito' }
Expand-Archive $tmp -DestinationPath $cartella
Remove-Item $tmp
Copy-Item build\appicon.png (Join-Path $cartella 'icona.png')

$zip = Join-Path $radice 'dist\FinanceTracker-mac.zip'
if (Test-Path $zip) { Remove-Item $zip -Force }
Compress-Archive -Path $cartella -DestinationPath $zip
Remove-Item $cartella -Recurse -Force
Write-Host ("Creato: {0} ({1:N0} MB)" -f $zip, ((Get-Item $zip).Length / 1MB))
