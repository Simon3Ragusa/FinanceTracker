# Comando rapido per iPhone

**Italiano** · [English](iphone-shortcut.md)

Aggiungi una spesa in pochi tocchi: scegli la categoria, scrivi importo e note, fatto. Il comando la manda nella
chat delle spese attraverso il tuo bot, e FinanceTracker la importa con **Esporta da Telegram**.

Il comando è uguale per tutti e non contiene niente di personale: token del bot, chat e categorie stanno nel file
`FinanceTracker.json` del tuo iCloud Drive.

> **Il codice QR è disattivato.** Inquadrato con la fotocamera, l'iPhone proponeva di cercarne il testo nel browser,
> token del bot compreso. Per ora crea a mano il file `FinanceTracker.json` (formato in fondo a questa pagina) in
> *iCloud Drive → Shortcuts*.

## 1. Prepara il bot (una volta)

1. In Telegram apri **@BotFather**, scrivi `/newbot` e scegli un nome e uno username (deve finire con `bot`).
2. BotFather ti risponde con il **token** (tipo `123456789:AAH…`). Copialo.
3. In FinanceTracker apri **Impostazioni → Telegram**. Telegram deve già essere collegato.
4. In fondo, nella sezione **Comando rapido per iPhone**, incolla il token e premi **Collega il bot**.
   L'app crea il canale «Spese FinanceTracker», ci aggiunge il bot e lo sceglie come chat delle spese.
   Il bot scrive un messaggio di prova nel canale.
5. Compare il **codice QR**: tienilo aperto per il passo 2.

## 2. Aggiungi il comando all'iPhone

**Link:** *da pubblicare.* Chi gestisce questo repository costruisce il comando una volta (vedi la ricetta qui
sotto), lo condivide con *Condividi → Copia link iCloud* e mette qui il link.

1. Apri il link sull'iPhone e tocca **Aggiungi comando rapido**.
2. Avvialo: la prima volta si apre la fotocamera. Inquadra il codice QR mostrato da FinanceTracker.
3. Da qui in poi: categoria → importo → note (facoltative). In alto compare la notifica «Aggiunta».

Per averlo a portata di mano, tieni premuto il comando e scegli **Aggiungi alla schermata Home**.
Puoi anche assegnarlo al tasto Azione o a *Impostazioni → Accessibilità → Tocco → Tocco posteriore*.

**Se cambi le categorie** nell'app, avvia il comando, scegli **↻ Aggiorna configurazione** in fondo all'elenco e
inquadra di nuovo il codice.

**Se il token finisce in mani sbagliate** (lo hai condiviso per errore): in @BotFather fai `/revoke` sul tuo bot.
Poi in FinanceTracker premi *Scollega il bot*, collegalo col token nuovo e usa ↻ nel comando.

## Ricetta del comando (per chi lo costruisce)

Nell'app **Comandi** crea un comando chiamato **FinanceTracker** con queste azioni, in quest'ordine. I nomi
sono quelli dell'iPhone in italiano, con l'inglese tra parentesi. «Variabile» vuol dire toccare il campo e
scegliere la variabile indicata.

**Configurazione**

1. **Ottieni file** (*Get File*): servizio *iCloud Drive*, «Mostra selettore documenti» **disattivato**,
   percorso `FinanceTracker.json`, «Errore se non trovato» **disattivato**.
2. **Se** (*If*): *File* **non ha alcun valore**
   1. **Scansiona codice QR o a barre** (*Scan QR/Barcode*)
   2. **Salva file** (*Save File*): input *Codice QR*, «Chiedi dove salvare» **disattivato**, percorso secondario
      `FinanceTracker.json`, «Sovrascrivi se il file esiste» **attivato**
3. **Fine se**
4. **Ottieni file**: come al punto 1, ma con «Errore se non trovato» **attivato**.
5. **Ottieni dizionario da input** (*Get Dictionary from Input*): input *File*
6. **Imposta variabile** (*Set Variable*): nome `Config`, valore *Dizionario*

**Scelta della categoria**

7. **Ottieni valore dizionario** (*Get Dictionary Value*): *Valore* per la chiave `categorie` in `Config`
8. **Aggiungi a variabile** (*Add to Variable*): *Valore dizionario* a `Scelte`
9. **Testo** (*Text*): `↻ Aggiorna configurazione`
10. **Aggiungi a variabile**: *Testo* a `Scelte`
11. **Scegli dall'elenco** (*Choose from List*): `Scelte`, richiesta `Categoria`
12. **Imposta variabile**: nome `Categoria`, valore *Elemento scelto*
13. **Se**: `Categoria` **è** `↻ Aggiorna configurazione`
    1. **Scansiona codice QR o a barre**
    2. **Salva file**: come al punto 2 (stesso percorso, sovrascrivi attivato)
    3. **Mostra notifica** (*Show Notification*): `Configurazione aggiornata`
    4. **Interrompi questo comando rapido** (*Stop This Shortcut*)
14. **Fine se**

**Importo e note**

15. **Chiedi input** (*Ask for Input*): tipo **Numero**, richiesta `Importo`, decimali consentiti, negativi no
16. **Imposta variabile**: nome `Importo`, valore *Input fornito*
17. **Chiedi input**: tipo **Testo**, richiesta `Note (facoltative)`
18. **Imposta variabile**: nome `Note`, valore *Input fornito*
19. **Testo**: `Categoria` `; ` `Importo` `; ` `Note`, cioè le tre variabili separate da punto e virgola e spazio
    (es. `Spesa; 12,5; pane`). Il punto e virgola evita confusione con la virgola dei decimali.
20. **Imposta variabile**: nome `Messaggio`, valore *Testo*

**Invio**

21. **Ottieni valore dizionario**: *Valore* per la chiave `token` in `Config`, poi **Imposta variabile** `Token`
22. **Ottieni valore dizionario**: *Valore* per la chiave `chat` in `Config`, poi **Imposta variabile** `Chat`
23. **Ottieni contenuti dell'URL** (*Get Contents of URL*):
    - URL: `https://api.telegram.org/bot` + variabile `Token` + `/sendMessage` (attaccati, senza spazi)
    - Metodo: **POST**. Corpo della richiesta: **JSON**, con due campi di tipo Testo: `chat_id` = `Chat`,
      `text` = `Messaggio`
24. **Mostra notifica**: `Aggiunta: ` + `Messaggio`

Prova il comando con il tuo QR. Poi condividilo (*Condividi → Copia link iCloud*) e metti il link qui sopra.
Il link contiene solo le azioni: token e chat restano nel file `FinanceTracker.json` di ciascuno.

### Cosa c'è nel codice QR

Un testo JSON con il token del bot, l'identificativo della chat (Bot API) e le categorie, prima le spese:

```json
{"v":1,"token":"123456789:AAH…","chat":"-1001234567890","categorie":["Casa","Spesa","…","Stipendio"]}
```
