# FinanceTracker

*[Read in English](README.md)*

App per tenere traccia di spese e guadagni, anche scritti in una chat Telegram o con un comando rapido
dall'iPhone. Mostra quanto puoi spendere ogni giorno fino al prossimo stipendio, il budget, le revisioni del saldo
e il confronto con l'estratto della banca. Funziona su **Windows** e **Mac**, in **italiano** o **inglese**, e i
dati restano solo sul tuo computer.

## Installazione

Un comando, una volta sola. Dopo, l'app si aggiorna da sola: quando esce una versione nuova te lo propone.

**Mac**: apri il Terminale (⌘ spazio, «Terminale») e incolla:

```bash
curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.sh | bash
```

Con `| bash -s browser` installi invece la versione che si apre in Safari/Chrome, con `| bash -s both` tutte e due.

**Windows**: apri PowerShell (tasto Windows, «PowerShell») e incolla:

```powershell
irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1 | iex
```

Per avere anche la versione browser:
`& ([scriptblock]::Create((irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1))) -Browser`

Al primo avvio una configurazione guidata ti chiede lingua, saldo, giorno dello stipendio, categorie e spese fisse.
Lo stesso comando serve anche per reinstallare o riparare l'app: i dati non vengono toccati.

> L'app non è firmata con un certificato Apple o Microsoft (costano). Per questo si installa con il comando
> e non scaricando il file dal browser: così il sistema non la blocca. Il comando scarica sempre dalle
> [release](https://github.com/Simon3Ragusa/FinanceTracker/releases) di questo repository e ne controlla
> l'impronta SHA-256.

## Cosa fa

- **Panoramica**: quanto puoi spendere oggi, spese ed entrate del mese confrontate con il precedente, spese giorno
  per giorno o settimana per settimana, dove vanno i soldi, tutti i movimenti con ricerca e filtri.
- **Analisi**: più mesi insieme: mese per mese, categorie nel tempo, tabella categorie × mesi, giorno della
  settimana, momento della giornata, calendario, spese più grandi e posti dove spendi di più.
- **Previsione** (da stipendio a stipendio): `(saldo di oggi − costi fissi in arrivo − obiettivo) ÷ giorni allo
  stipendio`. L'obiettivo è arrivare allo stipendio con quello che avevi prima del precedente più la cifra *da
  mettere da parte*. Il ritmo attuale conta solo le spese variabili (niente costi fissi, categorie escluse dai
  grafici, spese singole sopra la soglia *straordinaria*) e dà il saldo previsto allo stipendio.
- **Budget**: un tetto mensile, totale e/o per categoria, con l'opzione di riportare l'avanzo e un avviso in chat
  quando una categoria arriva a una soglia.
- **Revisione**: inserisci il saldo reale del conto; l'app mostra la differenza con la sua stima e può
  registrarla come rettifica. I movimenti cambiati dopo una revisione vengono segnalati.
- **Confronto con la banca**: apri la lista movimenti scaricata dalla banca (CSV o Excel). L'app mostra cosa c'è in
  banca ma non nell'app (e lo aggiunge con un clic) e viceversa.
- **Costi fissi**: affitto, abbonamenti… registrati da soli ogni mese nel giorno indicato.

## Telegram e iPhone (facoltativo)

1. **Collegare Telegram** (Impostazioni → Telegram): servono `api_id` e `api_hash`, che crei una volta su
   [my.telegram.org](https://my.telegram.org) → *API development tools*. Poi fai l'accesso col tuo numero e scegli
   la chat delle spese.
2. **Comando rapido per iPhone**: crea un bot con [@BotFather](https://t.me/BotFather) (`/newbot`) e incolla il
   token in Impostazioni → Telegram → *Comando rapido per iPhone*. L'app crea il canale per le spese, ci aggiunge
   il bot e ti mostra un codice QR. Poi segui la [guida al comando rapido](docs/comando-rapido.md).

### Formato dei messaggi

```
Categoria, importo, note
```

- La categoria è riconosciuta per nome o alias (maiuscole indifferenti): `spesa, 12,50, Esselunga`.
- Il segno dell'importo è ignorato: spesa o guadagno lo decide la categoria.
- Decimali: `12.50` oppure `12,50`. Con `;` come separatore non ci sono ambiguità: `Spesa; 12,50; pane`
  (è il formato del comando rapido).
- Migliaia: in italiano `1.500` e `1.500,75`; in inglese `1,500` e `1,500.75`.
- Le note sono facoltative.

**Esporta da Telegram** legge i messaggi nuovi, mostra cosa verrà salvato (con le categorie sconosciute da
assegnare e i messaggi non validi) e li scrive solo dopo la tua conferma. Ogni messaggio ha un riferimento
univoco, quindi non può essere importato due volte; *Rileggi tutta la chat* recupera quello che manca. Se attivo,
i messaggi vengono segnati con ✅ (salvato) o ❌ (scartato). La chat non viene mai svuotata: è il tuo backup.

### Comandi in chat (con l'app aperta)

`/saldo`, `/budget`, `/previsione`, `/mese`, `/report` (mese precedente), `/aiuto`, anche in inglese
(`/balance`, `/forecast`, `/month`, `/help`). L'app risponde con un messaggio 📒; i messaggi che iniziano con `/` o
📒 vengono ignorati dall'export. Può anche mandare il report mensile il primo del mese, i promemoria di revisione
e gli avvisi del budget (Impostazioni → Telegram).

## Dove sono i dati

Mac: `~/Library/Application Support/FinanceTracker`. Windows: `%APPDATA%\FinanceTracker`.
Contiene impostazioni, estratti mensili, revisioni e sessione Telegram, separati dal programma: aggiornare o
reinstallare non li tocca. Solo il tuo utente può leggerli.

- **Estratti**: un file Excel per mese (`EstrattoConto_Novembre2026.xlsx`, o `Statement_November2026.xlsx` in
  inglese) con riepilogo, settimane e grafico. Il foglio *Movimenti* è la fonte di verità: se correggi una riga in
  Excel, l'app legge la modifica. Tieni il file chiuso in Excel mentre l'app salva.
- **Backup**: a ogni avvio (al massimo uno al giorno) l'app salva uno zip di impostazioni ed estratti nella
  sottocartella `backup`, tenendo gli ultimi 14. La sessione Telegram non finisce mai nei backup.
- **Credenziali**: `api_id`/`api_hash` e token del bot stanno solo in `settings.json`, mai nel codice. Il file di
  sessione dà accesso al tuo account Telegram: non condividerlo.

## Lingua

Si sceglie nella configurazione iniziale o in Impostazioni → Generale. Vale per l'app, i messaggi in chat, i nuovi
file Excel e le categorie proposte all'inizio. I file già esistenti mantengono il nome e vengono letti in entrambe
le lingue; i comandi in chat funzionano in tutte e due.

## Sviluppo

Le istruzioni per lo sviluppo (in inglese) sono nel [README inglese](README.md#development).
