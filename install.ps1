# Installs (or updates) FinanceTracker on Windows, downloading the latest version published on GitHub.
# Paste in PowerShell:
#   irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1 | iex
# Also the version that opens in the browser:
#   & ([scriptblock]::Create((irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1))) -Browser
# The data stays where it is (%APPDATA%\FinanceTracker): reinstalling does not touch it.
# Messages follow the language of the system (Italian or English).
param([switch]$Browser, [string]$Dir = (Join-Path $env:LOCALAPPDATA 'Programs\FinanceTracker'), [switch]$NoShortcuts)

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'   # without the progress bar the download is much faster
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    $it = (Get-UICulture).TwoLetterISOLanguageName -eq 'it'
    function Msg([string]$italian, [string]$english) { if ($it) { $italian } else { $english } }

    $base = 'https://github.com/Simon3Ragusa/FinanceTracker/releases/latest/download'
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("FinanceTracker-" + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Force $tmp | Out-Null

    function Get-ReleaseFile([string]$name) {
        $file = Join-Path $tmp $name
        try { Invoke-WebRequest -UseBasicParsing "$base/$name" -OutFile $file }
        catch { throw (Msg "Download di $name non riuscito: sei online? ($($_.Exception.Message))" "Download of $name failed: are you online? ($($_.Exception.Message))") }
        return $file
    }

    try {
        Write-Host ("`n> " + (Msg "Cerco l'ultima versione" 'Looking for the latest version')) -ForegroundColor Cyan
        $sums = @{}
        foreach ($line in Get-Content (Get-ReleaseFile 'SHA256SUMS')) {
            $p = $line -split '\s+', 2
            if ($p.Count -eq 2) { $sums[$p[1].TrimStart('*')] = $p[0].ToLower() }
        }

        New-Item -ItemType Directory -Force $Dir | Out-Null
        $desktop = [Environment]::GetFolderPath('Desktop')
        $start = Join-Path ([Environment]::GetFolderPath('Programs')) 'FinanceTracker'
        $sh = New-Object -ComObject WScript.Shell
        $icon = Join-Path $Dir 'FinanceTracker.exe'

        function Install-Program([string]$source, [string]$name, [string]$shortcut, [string]$description) {
            Write-Host ("> " + (Msg "Scarico $name" "Downloading $name")) -ForegroundColor Cyan
            $file = Get-ReleaseFile $source
            if ((Get-FileHash $file -Algorithm SHA256).Hash.ToLower() -ne $sums[$source]) {
                throw (Msg "Il file $source è arrivato danneggiato: riprova." "The file $source arrived damaged: try again.")
            }
            Unblock-File $file
            $dest = Join-Path $Dir $name
            # while it is open it cannot be overwritten, but it can be renamed: the old copy is deleted at the next start
            $old = Join-Path $Dir ".$name.old"
            Remove-Item $old -Force -ErrorAction SilentlyContinue
            if (Test-Path $dest) { Move-Item $dest $old -Force }
            Move-Item $file $dest -Force
            if (-not $NoShortcuts) {
                New-Item -ItemType Directory -Force $start | Out-Null
                foreach ($lnk in @((Join-Path $desktop $shortcut), (Join-Path $start $shortcut))) {
                    $c = $sh.CreateShortcut($lnk)
                    $c.TargetPath = $dest
                    $c.WorkingDirectory = $Dir
                    $c.IconLocation = "$icon,0"
                    $c.Description = $description
                    $c.Save()
                }
            }
            Write-Host ("  " + (Msg 'installato' 'installed') + ": $dest") -ForegroundColor Green
        }

        Install-Program 'FinanceTracker-windows.exe' 'FinanceTracker.exe' 'FinanceTracker.lnk' 'FinanceTracker'
        if ($Browser) {
            Install-Program 'FinanceTracker-server-windows.exe' 'FinanceTracker-server.exe' 'FinanceTracker (browser).lnk' `
                (Msg 'FinanceTracker nel browser (lascia aperta la finestra nera)' 'FinanceTracker in the browser (keep the black window open)')
        }
        Write-Host ("`n" + (Msg 'Fatto: apri FinanceTracker dal collegamento sul Desktop o dal menu Start.' 'Done: open FinanceTracker from the shortcut on the Desktop or from the Start menu.')) -ForegroundColor Green
        Write-Host (Msg "D'ora in poi l'app si aggiorna da sola: quando esce una versione nuova te lo propone." 'From now on the app updates itself: when a new version comes out it offers it to you.')
        if ($Browser) { Write-Host (Msg 'Le due versioni usano gli stessi dati: aprine una alla volta.' 'The two versions use the same data: open one at a time.') }
    } catch {
        Write-Host "`nX $($_.Exception.Message)" -ForegroundColor Red
    } finally {
        Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
    }
}
