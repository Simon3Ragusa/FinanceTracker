# FinanceTracker su Mac

Ci sono due modi di usarlo. Puoi installarne uno o tutti e due:

- **App** (consigliata): una normale applicazione con la sua finestra, in Applicazioni.
  La prima volta va compilata sul Mac: ci vogliono circa 10 minuti e un paio di GB di spazio per gli strumenti.
- **Browser**: si apre in Safari o Chrome, già pronta (circa 50 MB). Un collegamento sul Desktop la avvia.

Tutte e due usano gli stessi dati, che stanno solo sul tuo Mac (`~/Library/Application Support/FinanceTracker`).
**Aprine una alla volta**: se l'altra è già aperta, ti avvisa e non parte.

## Installazione

1. Fai doppio clic su `FinanceTracker-mac.zip`: nei Download compare la cartella `FinanceTracker`.
2. Apri **Terminale** (⌘ spazio, scrivi «Terminale», Invio) e incolla **uno** di questi comandi:

   | Cosa vuoi | Comando |
   |---|---|
   | App con finestra | `bash ~/Downloads/FinanceTracker/installa.sh` |
   | Versione browser | `bash ~/Downloads/FinanceTracker/installa.sh browser` |
   | Tutte e due | `bash ~/Downloads/FinanceTracker/installa.sh entrambe` |

   Per l'**app**:
   - Serve **Homebrew**: se non ce l'hai, incolla nel Terminale il comando in cima a https://brew.sh, poi rilancia.
   - Se si apre una finestra per gli «Strumenti da riga di comando», clicca **Installa**, aspetta e rilancia lo stesso comando.

La prima volta l'app ti chiede saldo del conto, giorno dello stipendio, categorie e spese fisse.

## Uso di tutti i giorni

- **App:** aprila da Launchpad o Spotlight (⌘ spazio, «FinanceTracker»), oppure tienila nel Dock.
- **Browser:** doppio clic su **FinanceTracker (browser)** sul Desktop. Si apre una finestra del Terminale e l'app nel browser,
  all'indirizzo http://localhost:34560.
  - Lascia aperta la finestra del Terminale finché usi l'app; chiudendola l'app si spegne.
    Se il Mac chiede se terminare il processo, rispondi **Termina**.
  - Il server risponde solo al tuo Mac: dagli altri dispositivi della rete non è raggiungibile.
- **Aggiornamenti:** estrai lo zip nuovo al posto di quello vecchio e rilancia lo stesso comando. I dati non vengono toccati.

## Spese da Telegram (facoltativo)

Puoi scrivere le spese in una chat di Telegram, anche dal telefono. L'app le importa quando premi **Esporta da Telegram**.

1. Vai su https://my.telegram.org, accedi col tuo numero e apri **API development tools**.
   Crea un'app: nome e descrizione a piacere, piattaforma «Desktop».
   Ti mostra **App api_id** e **App api_hash**.
2. In FinanceTracker apri **Impostazioni → Telegram**, incolla api_id e api_hash e premi **Salva**.
3. Scrivi il numero di telefono e premi **Invia codice**. Il codice arriva *dentro Telegram*, non per SMS: scrivilo e premi **Accedi**.
   Se hai la verifica in due passaggi, ti chiede anche la password di Telegram.
4. Premi **Scegli chat** e scegli dove scriverai le spese. La più semplice è **Messaggi salvati**.

Come scrivere una spesa (un messaggio per spesa):

```
Cibo fuori, 12,50, pizza
spesa, 23.40, supermercato
Stipendio, 1500
```

- La categoria va per prima; le note sono facoltative.
- Se usi la virgola nei decimali, separa le parti con `;`: `Spesa; 12,50; pane`.
- Spesa o entrata lo decide la categoria.

Con l'app aperta puoi anche scrivere in chat `/saldo`, `/budget`, `/previsione`, `/mese` o `/aiuto` e ti risponde.
