# Installa (o aggiorna) FinanceTracker su Windows, scaricando l'ultima versione pubblicata su GitHub.
# Da incollare in PowerShell:
#   irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1 | iex
# Anche la versione che si apre nel browser:
#   & ([scriptblock]::Create((irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1))) -Browser
# I dati restano dove sono (%APPDATA%\FinanceTracker): reinstallare non li tocca.
param([switch]$Browser, [string]$Cartella = (Join-Path $env:LOCALAPPDATA 'Programs\FinanceTracker'), [switch]$SenzaCollegamenti)

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'   # senza la barra il download è molto più veloce
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    $base = 'https://github.com/Simon3Ragusa/FinanceTracker/releases/latest/download'
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("FinanceTracker-" + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Force $tmp | Out-Null

    function Scarica([string]$nome) {
        $file = Join-Path $tmp $nome
        try { Invoke-WebRequest -UseBasicParsing "$base/$nome" -OutFile $file }
        catch { throw "Download di $nome non riuscito: sei online? ($($_.Exception.Message))" }
        return $file
    }

    try {
        Write-Host "`n> Cerco l'ultima versione" -ForegroundColor Cyan
        $somme = @{}
        foreach ($riga in Get-Content (Scarica 'SHA256SUMS')) {
            $p = $riga -split '\s+', 2
            if ($p.Count -eq 2) { $somme[$p[1].TrimStart('*')] = $p[0].ToLower() }
        }

        New-Item -ItemType Directory -Force $Cartella | Out-Null
        $desktop = [Environment]::GetFolderPath('Desktop')
        $start = Join-Path ([Environment]::GetFolderPath('Programs')) 'FinanceTracker'
        $sh = New-Object -ComObject WScript.Shell
        $icona = Join-Path $Cartella 'FinanceTracker.exe'

        function Installa([string]$sorgente, [string]$nome, [string]$collegamento, [string]$descrizione) {
            Write-Host "> Scarico $nome" -ForegroundColor Cyan
            $file = Scarica $sorgente
            if ((Get-FileHash $file -Algorithm SHA256).Hash.ToLower() -ne $somme[$sorgente]) {
                throw "Il file $sorgente è arrivato danneggiato: riprova."
            }
            Unblock-File $file
            $dest = Join-Path $Cartella $nome
            # se è aperto non si può sovrascrivere, ma si può rinominare: la copia vecchia si cancella al prossimo avvio
            $vecchio = Join-Path $Cartella ".$nome.vecchio"
            Remove-Item $vecchio -Force -ErrorAction SilentlyContinue
            if (Test-Path $dest) { Move-Item $dest $vecchio -Force }
            Move-Item $file $dest -Force
            if (-not $SenzaCollegamenti) {
                New-Item -ItemType Directory -Force $start | Out-Null
                foreach ($lnk in @((Join-Path $desktop $collegamento), (Join-Path $start $collegamento))) {
                    $c = $sh.CreateShortcut($lnk)
                    $c.TargetPath = $dest
                    $c.WorkingDirectory = $Cartella
                    $c.IconLocation = "$icona,0"
                    $c.Description = $descrizione
                    $c.Save()
                }
            }
            Write-Host "  installato: $dest" -ForegroundColor Green
        }

        Installa 'FinanceTracker-windows.exe' 'FinanceTracker.exe' 'FinanceTracker.lnk' 'FinanceTracker'
        if ($Browser) {
            Installa 'FinanceTracker-server-windows.exe' 'FinanceTracker-server.exe' 'FinanceTracker (browser).lnk' 'FinanceTracker nel browser (lascia aperta la finestra nera)'
        }
        Write-Host "`nFatto: apri FinanceTracker dal collegamento sul Desktop o dal menu Start." -ForegroundColor Green
        Write-Host "D'ora in poi l'app si aggiorna da sola: quando esce una versione nuova te lo propone."
        if ($Browser) { Write-Host "Le due versioni usano gli stessi dati: aprine una alla volta." }
    } catch {
        Write-Host "`nX $($_.Exception.Message)" -ForegroundColor Red
    } finally {
        Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
    }
}
