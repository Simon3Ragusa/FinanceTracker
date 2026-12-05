#!/bin/bash
# Installs (or updates) FinanceTracker on Mac, downloading the latest version published on GitHub.
# Paste in the Terminal:
#   curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.sh | bash
#   curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.sh | bash -s browser
#   curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.sh | bash -s both
# app      = the app with its own window, in Applications (recommended)
# browser  = the version that opens in Safari/Chrome, with a shortcut on the Desktop
# The data stays where it is (~/Library/Application Support/FinanceTracker): reinstalling does not touch it.
# Messages follow the language of the system (Italian or English).
set -euo pipefail

repo="Simon3Ragusa/FinanceTracker"
base="https://github.com/$repo/releases/latest/download"
choice="${1:-app}"
[ "$choice" = entrambe ] && choice=both   # name used by the first versions

lang="${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}"
if [ -z "$lang" ] && command -v defaults >/dev/null; then lang="$(defaults read -g AppleLocale 2>/dev/null || true)"; fi
msg() { case "$lang" in it*) printf '%s' "$1" ;; *) printf '%s' "$2" ;; esac; }

step() { printf '\n\033[1m▸ %s\033[0m\n' "$1"; }
fail() { printf '\n\033[31m✗ %s\033[0m\n' "$1" >&2; exit 1; }

[ "$(uname -s)" = "Darwin" ] || fail "$(msg "Questo comando è per Mac. Su Windows usa install.ps1 (vedi il README)." "This command is for Mac. On Windows use install.ps1 (see the README).")"
case "$choice" in app|browser|both) ;; *) fail "$(msg "Scelta sconosciuta «$choice»: usa app, browser oppure both." "Unknown choice \"$choice\": use app, browser or both.")" ;; esac

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# downloads a file of the latest release and checks its SHA-256 fingerprint
fetch() {
  curl -fsSL -o "$tmp/$1" "$base/$1" || fail "$(msg "Download di $1 non riuscito: sei online?" "Download of $1 failed: are you online?")"
  local expected
  expected="$(awk -v f="$1" '$2 == f || $2 == "*" f { print $1 }' "$tmp/SHA256SUMS")"
  [ -n "$expected" ] || fail "$(msg "La release non contiene $1." "The release does not contain $1.")"
  [ "$(shasum -a 256 "$tmp/$1" | cut -d' ' -f1)" = "$expected" ] || fail "$(msg "Il file $1 è arrivato danneggiato: riprova." "The file $1 arrived damaged: try again.")"
}

step "$(msg "Cerco l'ultima versione" "Looking for the latest version")"
curl -fsSL -o "$tmp/SHA256SUMS" "$base/SHA256SUMS" || fail "$(msg "Non riesco a scaricare FinanceTracker da GitHub: sei online?" "I cannot download FinanceTracker from GitHub: are you online?")"

dest_app=""
install_app() {
  step "$(msg "Scarico l'app" "Downloading the app")"
  fetch FinanceTracker-mac.zip
  ditto -x -k "$tmp/FinanceTracker-mac.zip" "$tmp/app"
  [ -d "$tmp/app/FinanceTracker.app" ] || fail "$(msg "Lo zip non contiene FinanceTracker.app." "The zip does not contain FinanceTracker.app.")"
  osascript -e 'quit app "FinanceTracker"' >/dev/null 2>&1 || true
  # in Applications if it is writable (the automatic updates need it too), otherwise in the home folder
  local dir="/Applications"
  [ -w "$dir" ] || { dir="$HOME/Applications"; mkdir -p "$dir"; }
  dest_app="$dir/FinanceTracker.app"
  rm -rf "$dest_app"
  ditto "$tmp/app/FinanceTracker.app" "$dest_app"
  xattr -dr com.apple.quarantine "$dest_app" 2>/dev/null || true
  printf '\033[32m✓ %s: %s\033[0m %s\n' "$(msg "App installata" "App installed")" "$dest_app" "$(msg "(Launchpad o Spotlight: «FinanceTracker»)" "(Launchpad or Spotlight: \"FinanceTracker\")")"
}

install_browser() {
  local file=FinanceTracker-server-mac-intel
  [ "$(uname -m)" = "arm64" ] && file=FinanceTracker-server-mac-arm64   # Apple chip (M1, M2…)
  step "$(msg "Scarico la versione browser" "Downloading the browser version")"
  fetch "$file"
  local dest="$HOME/Applications/FinanceTracker-browser"
  local shortcut="$HOME/Desktop/FinanceTracker (browser).command"
  pkill -f "$dest/FinanceTracker-server" 2>/dev/null || true
  mkdir -p "$dest"
  mv -f "$tmp/$file" "$dest/FinanceTracker-server"
  chmod +x "$dest/FinanceTracker-server"
  xattr -dr com.apple.quarantine "$dest" 2>/dev/null || true
  curl -fsSL -o "$dest/icon.png" "https://raw.githubusercontent.com/$repo/main/desktop/build/appicon.png" 2>/dev/null || true
  rm -f "$dest/icona.png"   # name used by the first versions

  # shortcut on the Desktop: double click = starts the server and opens the browser
  cat > "$shortcut" <<END
#!/bin/bash
# FinanceTracker (browser): keep this window open while you use the app, close it to turn it off.
clear
exec "$dest/FinanceTracker-server"
END
  chmod +x "$shortcut"
  xattr -d com.apple.quarantine "$shortcut" 2>/dev/null || true
  [ -f "$dest/icon.png" ] && osascript -l JavaScript -e "ObjC.import('AppKit'); \$.NSWorkspace.sharedWorkspace.setIconForFileOptions(\$.NSImage.alloc.initWithContentsOfFile('$dest/icon.png'), '$shortcut', 0)" >/dev/null 2>&1 || true
  # shortcuts of the first versions (zip), if any
  rm -f "$HOME/Desktop/FinanceTracker.command"
  [ -f "$HOME/Applications/FinanceTracker/FinanceTracker-server" ] && rm -rf "$HOME/Applications/FinanceTracker"
  printf '\033[32m✓ %s\033[0m\n' "$(msg "Versione browser installata: sul Desktop c'è «FinanceTracker (browser)»" "Browser version installed: on the Desktop there is \"FinanceTracker (browser)\"")"
}

case "$choice" in
  app)     install_app;     open "$dest_app" ;;
  browser) install_browser; open "$HOME/Desktop/FinanceTracker (browser).command" ;;
  both)    install_browser; install_app; open "$dest_app" ;;
esac
echo
msg "Fatto. D'ora in poi l'app si aggiorna da sola: quando esce una versione nuova te lo propone." "Done. From now on the app updates itself: when a new version comes out it offers it to you."
echo
[ "$choice" = both ] && msg "Le due versioni usano gli stessi dati: aprine una alla volta." "The two versions use the same data: open one at a time." && echo
exit 0
