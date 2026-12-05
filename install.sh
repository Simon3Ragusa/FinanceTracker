#!/bin/bash
# Installa (o aggiorna) FinanceTracker su Mac, scaricando l'ultima versione pubblicata su GitHub.
# Da incollare nel Terminale:
#   curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.sh | bash
#   curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.sh | bash -s browser
#   curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.sh | bash -s entrambe
# app      = l'app con la sua finestra, in Applicazioni (consigliata)
# browser  = la versione che si apre in Safari/Chrome, con un collegamento sul Desktop
# I dati restano dove sono (~/Library/Application Support/FinanceTracker): reinstallare non li tocca.
set -euo pipefail

repo="Simon3Ragusa/FinanceTracker"
base="https://github.com/$repo/releases/latest/download"
scelta="${1:-app}"

passo() { printf '\n\033[1m▸ %s\033[0m\n' "$1"; }
ferma() { printf '\n\033[31m✗ %s\033[0m\n' "$1" >&2; exit 1; }

[ "$(uname -s)" = "Darwin" ] || ferma "Questo comando è per Mac. Su Windows usa install.ps1 (vedi il README)."
case "$scelta" in app|browser|entrambe) ;; *) ferma "Scelta sconosciuta «$scelta»: usa app, browser oppure entrambe." ;; esac

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# scarica un file dell'ultima release e controlla la sua impronta SHA-256
scarica() {
  curl -fsSL -o "$tmp/$1" "$base/$1" || ferma "Download di $1 non riuscito: sei online?"
  local atteso
  atteso="$(awk -v f="$1" '$2 == f || $2 == "*" f { print $1 }' "$tmp/SHA256SUMS")"
  [ -n "$atteso" ] || ferma "La release non contiene $1."
  [ "$(shasum -a 256 "$tmp/$1" | cut -d' ' -f1)" = "$atteso" ] || ferma "Il file $1 è arrivato danneggiato: riprova."
}

passo "Cerco l'ultima versione"
curl -fsSL -o "$tmp/SHA256SUMS" "$base/SHA256SUMS" || ferma "Non riesco a scaricare FinanceTracker da GitHub: sei online?"

dest_app=""
installa_app() {
  passo "Scarico l'app"
  scarica FinanceTracker-mac.zip
  ditto -x -k "$tmp/FinanceTracker-mac.zip" "$tmp/app"
  [ -d "$tmp/app/FinanceTracker.app" ] || ferma "Lo zip non contiene FinanceTracker.app."
  osascript -e 'quit app "FinanceTracker"' >/dev/null 2>&1 || true
  # in Applicazioni se si può scrivere (serve anche agli aggiornamenti automatici), altrimenti nella cartella personale
  local cartella="/Applications"
  [ -w "$cartella" ] || { cartella="$HOME/Applications"; mkdir -p "$cartella"; }
  dest_app="$cartella/FinanceTracker.app"
  rm -rf "$dest_app"
  ditto "$tmp/app/FinanceTracker.app" "$dest_app"
  xattr -dr com.apple.quarantine "$dest_app" 2>/dev/null || true
  printf '\033[32m✓ App installata: %s\033[0m (Launchpad o Spotlight: «FinanceTracker»)\n' "$dest_app"
}

installa_browser() {
  local file=FinanceTracker-server-mac-intel
  [ "$(uname -m)" = "arm64" ] && file=FinanceTracker-server-mac-arm64   # chip Apple (M1, M2…)
  passo "Scarico la versione browser"
  scarica "$file"
  local dest="$HOME/Applications/FinanceTracker-browser"
  local collegamento="$HOME/Desktop/FinanceTracker (browser).command"
  pkill -f "$dest/FinanceTracker-server" 2>/dev/null || true
  mkdir -p "$dest"
  mv -f "$tmp/$file" "$dest/FinanceTracker-server"
  chmod +x "$dest/FinanceTracker-server"
  xattr -dr com.apple.quarantine "$dest" 2>/dev/null || true
  curl -fsSL -o "$dest/icona.png" "https://raw.githubusercontent.com/$repo/main/desktop/build/appicon.png" 2>/dev/null || true

  # collegamento sul Desktop: doppio clic = avvia il server e apre il browser
  cat > "$collegamento" <<FINE
#!/bin/bash
# FinanceTracker (browser): lascia aperta questa finestra mentre usi l'app, chiudila per spegnerla.
clear
exec "$dest/FinanceTracker-server"
FINE
  chmod +x "$collegamento"
  xattr -d com.apple.quarantine "$collegamento" 2>/dev/null || true
  [ -f "$dest/icona.png" ] && osascript -l JavaScript -e "ObjC.import('AppKit'); \$.NSWorkspace.sharedWorkspace.setIconForFileOptions(\$.NSImage.alloc.initWithContentsOfFile('$dest/icona.png'), '$collegamento', 0)" >/dev/null 2>&1 || true
  # collegamenti delle prime versioni (zip), se ci sono
  rm -f "$HOME/Desktop/FinanceTracker.command"
  [ -f "$HOME/Applications/FinanceTracker/FinanceTracker-server" ] && rm -rf "$HOME/Applications/FinanceTracker"
  printf '\033[32m✓ Versione browser installata: sul Desktop c'"'"'è «FinanceTracker (browser)»\033[0m\n'
}

case "$scelta" in
  app)      installa_app;     open "$dest_app" ;;
  browser)  installa_browser; open "$HOME/Desktop/FinanceTracker (browser).command" ;;
  entrambe) installa_browser; installa_app; open "$dest_app" ;;
esac
echo
echo "Fatto. D'ora in poi l'app si aggiorna da sola: quando esce una versione nuova te lo propone."
[ "$scelta" = entrambe ] && echo "Le due versioni usano gli stessi dati: aprine una alla volta."
exit 0
