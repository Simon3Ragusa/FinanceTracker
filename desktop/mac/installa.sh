#!/bin/bash
# Installa FinanceTracker su Mac. Dal Terminale:
#   bash ~/Downloads/FinanceTracker/installa.sh            app con la sua finestra, in Applicazioni (consigliata)
#   bash ~/Downloads/FinanceTracker/installa.sh browser    versione browser: collegamento sul Desktop, niente da compilare
#   bash ~/Downloads/FinanceTracker/installa.sh entrambe   tutte e due
# Le due versioni usano gli stessi dati (~/Library/Application Support/FinanceTracker), una alla volta.
# Si può rilanciare con uno zip nuovo per aggiornare: i dati non vengono toccati.
set -euo pipefail
qui="$(cd "$(dirname "$0")" && pwd)"
scelta="${1:-app}"

passo() { printf '\n\033[1m▸ %s\033[0m\n' "$1"; }
ferma() { printf '\n\033[31m✗ %s\033[0m\n' "$1"; exit 1; }

# ------------------------------------------------------------------ app con finestra (compilata qui)
installa_app() {
  local sorgenti="$qui/sorgenti"
  [ -d "$sorgenti" ] || ferma "Manca la cartella «sorgenti» nello zip."

  # strumenti di Apple (compilatore): se mancano il Mac apre una finestra per installarli
  if ! xcode-select -p >/dev/null 2>&1; then
    xcode-select --install || true
    ferma "Installa gli «Strumenti da riga di comando» nella finestra che si è aperta, poi rilancia lo stesso comando."
  fi
  if ! command -v brew >/dev/null 2>&1; then
    for b in /opt/homebrew/bin/brew /usr/local/bin/brew; do [ -x "$b" ] && eval "$("$b" shellenv)"; done
  fi
  command -v brew >/dev/null 2>&1 || ferma "Manca Homebrew: installalo da https://brew.sh (un comando da incollare nel Terminale), poi rilancia."
  passo "Controllo Go e Node"
  command -v go   >/dev/null 2>&1 || brew install go
  command -v node >/dev/null 2>&1 || brew install node
  export PATH="$PATH:$(go env GOPATH)/bin"
  if ! command -v wails >/dev/null 2>&1; then
    passo "Installo Wails"
    go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
  fi

  passo "Compilo FinanceTracker (qualche minuto la prima volta)"
  local piattaforma=darwin/amd64
  [ "$(uname -m)" = "arm64" ] && piattaforma=darwin/arm64
  (cd "$sorgenti" && wails build -clean -trimpath -platform "$piattaforma")
  local app="$sorgenti/build/bin/FinanceTracker.app"
  [ -d "$app" ] || ferma "Compilazione non riuscita: manda il messaggio qui sopra a chi ti ha dato l'app."

  passo "Installo in Applicazioni"
  osascript -e 'quit app "FinanceTracker"' >/dev/null 2>&1 || true
  dest_app="/Applications/FinanceTracker.app"
  if ! { rm -rf "$dest_app" && cp -R "$app" "$dest_app"; } 2>/dev/null; then
    mkdir -p "$HOME/Applications"
    dest_app="$HOME/Applications/FinanceTracker.app"
    rm -rf "$dest_app" && cp -R "$app" "$dest_app"
  fi
  xattr -dr com.apple.quarantine "$dest_app" 2>/dev/null || true
  printf '\033[32m✓ App installata: %s\033[0m (Launchpad o Spotlight: «FinanceTracker»)\n' "$dest_app"
}

# ------------------------------------------------------------------ versione browser (già compilata)
installa_browser() {
  local dest="$HOME/Applications/FinanceTracker-browser"
  local collegamento="$HOME/Desktop/FinanceTracker (browser).command"
  local server="$qui/FinanceTracker-server-intel"
  [ "$(uname -m)" = "arm64" ] && server="$qui/FinanceTracker-server-arm64"   # chip Apple (M1, M2…)
  [ -f "$server" ] || ferma "Manca $server: lo zip è completo?"

  passo "Installo la versione browser"
  pkill -f "$dest/FinanceTracker-server" 2>/dev/null || true
  mkdir -p "$dest"
  cp "$server" "$dest/FinanceTracker-server"
  cp "$qui/icona.png" "$dest/icona.png" 2>/dev/null || true
  chmod +x "$dest/FinanceTracker-server"
  xattr -dr com.apple.quarantine "$dest" 2>/dev/null || true   # arriva da internet: senza, il Mac lo rifiuta

  # collegamento sul Desktop: doppio clic = avvia il server e apre il browser
  cat > "$collegamento" <<EOF
#!/bin/bash
# FinanceTracker (browser): lascia aperta questa finestra mentre usi l'app, chiudila per spegnerla.
clear
exec "$dest/FinanceTracker-server"
EOF
  chmod +x "$collegamento"
  xattr -d com.apple.quarantine "$collegamento" 2>/dev/null || true
  osascript -l JavaScript -e "ObjC.import('AppKit'); \$.NSWorkspace.sharedWorkspace.setIconForFileOptions(\$.NSImage.alloc.initWithContentsOfFile('$dest/icona.png'), '$collegamento', 0)" >/dev/null 2>&1 || true
  # il vecchio collegamento della prima versione, se c'è
  [ -f "$HOME/Desktop/FinanceTracker.command" ] && rm -f "$HOME/Desktop/FinanceTracker.command"
  [ -d "$HOME/Applications/FinanceTracker" ] && [ -f "$HOME/Applications/FinanceTracker/FinanceTracker-server" ] && rm -rf "$HOME/Applications/FinanceTracker"
  printf '\033[32m✓ Versione browser installata: sul Desktop c'"'"'è «FinanceTracker (browser)»\033[0m\n'
}

case "$scelta" in
  app)      installa_app;     open "$dest_app" ;;
  browser)  installa_browser; open "$HOME/Desktop/FinanceTracker (browser).command" ;;
  entrambe) installa_browser; installa_app; open "$dest_app" ;;
  *)        ferma "Scelta sconosciuta «$scelta»: usa app, browser oppure entrambe." ;;
esac
echo
echo "Le due versioni usano gli stessi dati: aprine una alla volta."
