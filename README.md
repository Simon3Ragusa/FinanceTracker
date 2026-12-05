# FinanceTracker

App desktop per tenere traccia di spese e guadagni (anche scritti in una chat Telegram), con previsione
fino al prossimo stipendio, budget, revisioni del saldo e confronto con l'estratto della banca.

Scritta in Go + Wails + Svelte (cartella `desktop/`): un solo `FinanceTracker.exe`, niente da installare.
Fino a dicembre 2026 era un'app Python/PyQt: il codice è nella cronologia git.

## Avvio

Collegamento **FinanceTracker** sul Desktop → `%LOCALAPPDATA%\Programs\FinanceTracker\FinanceTracker.exe`.
Al primo avvio su un computer nuovo parte una configurazione guidata (saldo, stipendio, categorie…).

## Sviluppo

Serve Go, Node e la CLI di Wails (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`).

```
cd desktop
.\dev.ps1            # app in sviluppo su una copia dei dati finti (http://localhost:34115)
.\dev.ps1 -Vuoto     # parte da zero, per provare la configurazione iniziale
go test ./...        # test (il test "golden" confronta i calcoli con la vecchia versione Python)
.\installa.ps1       # compila e aggiorna l'exe usato dal collegamento sul Desktop
.\pacchetto.ps1      # crea lo zip per Mac
```

### Due modi di aprire l'app (Windows e Mac)

- **Finestra** (Wails, `main.go`): l'app normale.
- **Browser** (`web.go`, build tag `web`): un piccolo server su http://localhost:34560 che risponde solo al computer stesso.
  Non usa cgo, quindi si compila per Mac anche da Windows.

Stesso codice (`app/`) e stessi dati. Una copia alla volta: un blocco sulla cartella dei dati impedisce che due copie
si sovrascrivano.

- Windows: `.\installa.ps1 -Browser` aggiunge anche il collegamento «FinanceTracker (browser)».
- Mac: `.\pacchetto.ps1` crea `dist\FinanceTracker-mac.zip`, con la versione browser già compilata (chip Apple e Intel)
  e i sorgenti per compilare l'app sul Mac. Istruzioni per chi lo usa: `desktop/mac/LEGGIMI.md`.

`devdata/` contiene solo dati **finti**: lo sviluppo non usa mai quelli veri.

## Dove sono i dati

I tuoi dati stanno in `%APPDATA%\FinanceTracker` (impostazioni, estratti conto, revisioni, sessione Telegram),
separati dal programma: puoi aggiornare o sostituire l'exe senza toccarli.

**Backup**: a ogni avvio (al massimo uno al giorno) l'app salva uno zip di configurazione ed estratti in
`%APPDATA%\FinanceTracker\backup`, tenendo gli ultimi 14. La sessione Telegram non finisce mai nei backup.

**Credenziali Telegram**: solo in `settings.json`, mai nel codice. I file di sessione danno accesso al tuo
account: non condividerli.

## Formato dei messaggi Telegram

```
Categoria, importo, note
```

- La categoria è riconosciuta per nome o alias (maiuscole indifferenti): `spesa, 12.5, Esselunga`.
- Il segno dell'importo è ignorato: spesa o guadagno lo decide la categoria.
- Decimali: `12.50`, oppure `12,50` (`Spesa, 12,50, pane` funziona), oppure usa `;` come separatore: `Spesa; 12,50; pane`.
- Le note sono facoltative.

## Flusso settimanale

1. **Esporta e salva** legge da Telegram i messaggi successivi al segnalibro (`data/segnalibro.json`,
   mostrato in fondo alla finestra).
2. Si apre una finestra di conferma con il periodo trovato, i movimenti, i costi fissi da registrare,
   le categorie sconosciute (da assegnare o scartare) e i messaggi non validi.
3. Alla conferma i movimenti vengono scritti nell'estratto del mese giusto e **solo dopo** avanza il segnalibro.
   Ogni messaggio ha un riferimento univoco (`TG-<id>`), quindi non può essere importato due volte.
4. Se attivo (Impostazioni), i messaggi in chat vengono segnati con ✅ (salvato) o ❌ (scartato).

**Log in chat** (Impostazioni, attivo di default): dopo ogni export, aggiunta a mano, aggiunta dal confronto
con la banca ed eliminazione, l'app scrive in chat un messaggio che inizia con 📒 (es. "Messaggi letti: 12").
I messaggi 📒 vengono ignorati dall'export. Se Telegram non è raggiungibile il log viene saltato in silenzio.

La chat non viene mai svuotata: è il backup. **Reimporta dalla chat…** (in fondo alla finestra) rilegge
tutta la chat e propone solo i messaggi che mancano negli estratti (es. righe cancellate o un file perso).

## Andamento spese

Il grafico a barre della panoramica ha due viste, scelte dal menu in alto a destra del grafico:
**Per settimana** (totale di ogni settimana del mese) e **Per giorno** (un giorno per barra, weekend evidenziati,
con l'importo mostrato solo sul giorno in cui hai speso di più).

## Saldo del conto

In Impostazioni c'è il saldo iniziale del conto con la sua data. La card **Saldo conto stimato** mostra
saldo iniziale + guadagni − spese (costi fissi compresi) registrati dopo quella data.
Confrontalo con il saldo reale in banca.

## Modifica dei movimenti

Doppio clic su un movimento (o tasto destro → **Modifica…**) per cambiarne data, categoria, importo o note.
Il riferimento (`TG-…`, `BANK-…`) resta lo stesso, quindi un messaggio modificato non viene reimportato.
Un costo fisso può essere modificato solo restando nel suo mese.

## Revisione (checkpoint)

**Correggi saldo** (barra laterale o link sotto la card *Saldo conto stimato*) o **Nuovo checkpoint**
(pagina **Revisione**): inserisci il saldo reale a una data. L'app mostra la differenza con lo stimato e,
se vuoi, la registra come movimento di rettifica nella categoria **Spese non registrate** (o
**Entrate non registrate** se il saldo reale è più alto), creata al primo utilizzo. Lo snapshot
(saldo reale, stimato, rettifica, spese/guadagni del periodo) è salvato in `data/revisioni.json`.

La pagina **Revisione** mostra lo storico dei checkpoint e i movimenti successivi all'ultimo, ancora da
revisionare. Se dopo la validazione aggiungi, modifichi o elimini movimenti precedenti, il checkpoint
appare come **⚠ cambiato** con l'importo dello scostamento. In Panoramica i movimenti già validati hanno ✓
accanto alla fonte.

Se non fai una revisione da più di N giorni (Impostazioni, default 14; 0 = mai) in Panoramica compare un
banner e, con l'app aperta, un promemoria in chat (al massimo uno al giorno).

## Budget

Pagina **Budget** (non compare in Panoramica). **Imposta budget** fissa un tetto mensile totale e/o per
categoria (0 = nessun limite); la colonna *Media* mostra la spesa media degli ultimi 3 mesi chiusi.
Per ogni mese vedi speso, rimanente, quanto puoi spendere al giorno e lo storico (l'esito dipende dal
budget totale; le categorie sforate sono elencate a parte). Opzioni: **riporta l'avanzo** (o lo sforamento)
al mese dopo, e **avviso in chat** quando una voce supera la soglia (default 80%) e quando la sfora.
Salvato in `data/budget.json`.

## Previsione (da stipendio a stipendio)

Pagina **Previsione** e card **Oggi puoi spendere** in Panoramica. Il periodo va dall'ultimo stipendio al prossimo
(giorno in Impostazioni; *automatico* = giorno dell'ultimo movimento nella categoria dello stipendio). Uno
stipendio registrato fino a 7 giorni prima del giorno previsto apre subito il nuovo periodo.

- **Puoi spendere al giorno** = (saldo stimato oggi − costi fissi ancora da addebitare nel periodo − obiettivo)
  ÷ giorni fino al giorno prima dello stipendio (oggi compreso).
- **Obiettivo**: arrivare allo stipendio con il saldo che avevi prima dello stipendio precedente più la cifra
  *da mettere da parte* (Impostazioni, default 100 €): il conto deve crescere di quella cifra a ogni periodo.
- **Per non andare in rosso**: lo stesso calcolo senza obiettivo (arrivare a 0 €).
- **Ritmo attuale**: spesa media al giorno nel periodo, esclusi costi fissi, categorie fuori grafico e
  *spese straordinarie* (singole spese oltre la soglia in Impostazioni, default 100 €): restano nel saldo ma non
  vengono proiettate sui giorni successivi. Da qui il **saldo previsto** allo stipendio e l'esito
  (🟢 obiettivo raggiunto, 🟡 niente rosso ma risparmio sotto obiettivo, 🔴 in rosso, con il giorno stimato).

Il calcolo usa i movimenti registrati: se l'ultimo export è di qualche giorno fa la pagina lo segnala.
In chat: `/previsione`.

## Confronto con il mese precedente

Le card Spese e Guadagni mostrano la variazione percentuale rispetto al mese prima (rossa se sfavorevole),
la card Saldo la differenza in euro. Per il mese in corso il confronto è con lo stesso periodo del mese
precedente (es. 1–12 ottobre contro 1–12 novembre); i dettagli sono nel tooltip.

## Automazioni in chat (con l'app aperta)

Ogni 2 minuti l'app controlla la chat:

- **Comandi**: scrivi `/saldo`, `/budget`, `/previsione`, `/mese`, `/report` (mese precedente) o `/aiuto` e l'app risponde
  con un messaggio 📒. I messaggi che iniziano con `/` vengono ignorati dall'export.
- **Report mensile**: all'inizio di ogni mese, il report del mese precedente (totali e confronto, categorie
  principali, budget, differenze rilevate in revisione, saldo a fine mese). Puoi inviarlo anche a mano dal
  menu ⋯ → *Invia in chat il report del mese*.
- **Promemoria di revisione** e **avvisi budget** (vedi sopra).

Si attivano o disattivano in Impostazioni. Lo stato (ultimo comando letto, report già inviati, avvisi già
dati) è in `data/stato.json`. L'esito dell'ultimo controllo è nel riquadro Telegram in basso a sinistra.

## Confronto con la banca

**Confronta con banca** importa l'estratto scaricato dall'home banking (`.csv` o `.xlsx`; per `.xls`
salvalo prima come `.xlsx`). Le colonne vengono riconosciute in automatico (correggibili, la scelta viene
ricordata) e ogni movimento bancario viene abbinato a uno registrato con lo stesso importo entro 4 giorni:

- **Da registrare**: in banca ma non registrati: spuntali, scegli la categoria e vengono aggiunti
  (fonte "Banca"). Se la descrizione contiene il nome o un alias di una categoria, viene proposta.
- **Non in banca**: registrati ma senza riscontro: di solito contanti.
- **Prelievi e giroconti**: ignorati, non sono spese.

## Estratti conto (`Estratti/EstrattoConto_<Mese><Anno>.xlsx`, es. `EstrattoConto_Ottobre2026.xlsx`)

| Foglio | Contenuto |
|---|---|
| **Riepilogo** | Totali (spese, guadagni, saldo, spese escluse dal grafico), totali per categoria, grafico a torta delle spese, tabella settimane × categorie |
| **Sett 1…N** | Settimane lun–dom del mese: matrice giorni × categorie con totali + dettaglio dei singoli movimenti |
| **Movimenti** | Tabella indicizzata di tutti i movimenti: è la fonte di verità che l'app rilegge |

Riepilogo e matrici usano formule `SUMIFS` sul foglio Movimenti: se correggi una riga a mano in Excel,
i totali si aggiornano e l'app legge la modifica. I file vanno chiusi in Excel quando l'app salva.

## Configurazione (`data/`)

- `categorie.json`: categorie, tipo, alias, flag "fuori grafico" (modificabili da **Categorie**).
  Se rinomini una categoria, l'app chiede se aggiornare anche i movimenti già salvati.
- `costi_fissi.json`: costi fissi (modificabili da **Costi fissi**). Vengono registrati a ogni export,
  una volta per mese, quando il giorno indicato è arrivato. **Applica costi fissi** li registra subito
  nel mese visualizzato. Se elimini un costo fisso da un mese, la riga resta a 0 € con la nota "annullato",
  così non viene registrato di nuovo.
- `settings.json`: cartella degli estratti, canale e credenziali Telegram (anche da **Impostazioni**).
