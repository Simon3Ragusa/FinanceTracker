package i18n

// Texts of the app package: errors shown by the interface, update, iPhone shortcut.

func init() {
	add(map[string][2]string{
		"app.not_available":        {"non disponibile nella versione web", "not available in the web version"},
		"app.already_open":         {"FinanceTracker è già aperto (nella finestra o nel browser): chiudi l'altra copia e riprova. Aperte insieme si sovrascriverebbero i dati a vicenda", "FinanceTracker is already open (in the window or in the browser): close the other copy and try again. Open together they would overwrite each other's data"},
		"app.choose_category":      {"scegli una categoria", "choose a category"},
		"app.amount_positive":      {"l'importo deve essere maggiore di zero", "the amount must be greater than zero"},
		"app.bad_month":            {"mese non valido: %q", "invalid month: %q"},
		"app.review_future":        {"la revisione non può essere nel futuro", "the review cannot be in the future"},
		"app.category_name":        {"ogni categoria deve avere un nome", "every category needs a name"},
		"app.category_twice":       {"la categoria «%s» compare due volte", "the category \"%s\" appears twice"},
		"app.fixed_cost_invalid":   {"controlla il costo fisso «%s»: servono descrizione, categoria, importo e giorno (1-31)", "check the fixed cost \"%s\": it needs description, category, amount and day (1-31)"},
		"app.bad_initial_date":     {"data del saldo iniziale non valida", "invalid date of the initial balance"},
		"app.bad_pay_day":          {"il giorno dello stipendio va da 1 a 31 (0 = automatico)", "the payday goes from 1 to 31 (0 = automatic)"},
		"app.statements_dir_title": {"Cartella degli estratti conto", "Folder of the statements"},
		"app.bad_credentials":      {"api_id deve essere un numero e api_hash una sequenza di 32 caratteri (li trovi su my.telegram.org)", "api_id must be a number and api_hash a sequence of 32 characters (you find them on my.telegram.org)"},
		"app.no_export":            {"nessun export in corso", "no export in progress"},
		"app.file_too_big":         {"il file è troppo grande (più di 20 MB): è davvero l'estratto della banca?", "the file is too big (more than 20 MB): is it really the bank statement?"},
		"app.open_bank_first":      {"apri prima il file della banca", "open the bank file first"},
		"app.mapping_incomplete":   {"indica almeno la colonna della data e quella dell'importo (o entrate e uscite)", "choose at least the date column and the amount column (or money in and money out)"},
		"app.no_valid_rows":        {"nessun movimento valido con queste colonne: controlla data e importo", "no valid transaction with these columns: check date and amount"},
		"app.no_comparison":        {"nessun confronto in corso", "no comparison in progress"},
		"app.bank_category":        {"scegli una categoria valida per ogni movimento da aggiungere", "choose a valid category for every transaction to add"},
		"app.no_statement":         {"l'estratto di questo mese non esiste ancora", "the statement of this month does not exist yet"},
		"app.telegram_first":       {"collega prima Telegram (qui sopra): serve per preparare la chat del bot", "connect Telegram first (above): it is needed to prepare the bot's chat"},

		// problem reports
		"report.too_short":      {"descrivi il problema in almeno 10 caratteri", "describe the problem in at least 10 characters"},
		"report.too_long":       {"la descrizione è troppo lunga (al massimo %d caratteri)", "the description is too long (at most %d characters)"},
		"report.technical":      {"Versione %s · %s · lingua %s", "Version %s · %s · language %s"},
		"report.off":            {"le segnalazioni non sono attive in questa versione", "reports are not active in this version"},
		"report.telegram_first": {"collega prima Telegram (Impostazioni → Telegram): la segnalazione parte dal tuo account", "connect Telegram first (Settings → Telegram): the report is sent from your account"},
		"report.wait":           {"hai appena inviato una segnalazione: riprova tra %d secondi", "you have just sent a report: try again in %d seconds"},
		"report.bot_missing":    {"il bot delle segnalazioni @%s non esiste o non è un bot", "the reports bot @%s does not exist or is not a bot"},

		// update
		"upd.unsupported_os": {"aggiornamento automatico non disponibile su questo sistema", "automatic update not available on this system"},
		"upd.offline":        {"non riesco a contattare GitHub (sei online?): %w", "cannot reach GitHub (are you online?): %w"},
		"upd.github_status":  {"GitHub ha risposto %s", "GitHub answered %s"},
		"upd.no_digest":      {"la release non contiene l'impronta di %s", "the release does not contain the digest of %s"},
		"upd.not_installed":  {"non è un'app installata: aggiornala con il comando di installazione", "this is not an installed app: update it with the install command"},
		"upd.manual":         {"questa copia non si aggiorna da sola: usa il comando di installazione", "this copy does not update itself: use the install command"},
		"upd.latest":         {"hai già l'ultima versione (%s)", "you already have the latest version (%s)"},
		"upd.cannot_write":   {"non posso scrivere in %s: rilancia il comando di installazione (%w)", "cannot write to %s: run the install command again (%w)"},
		"upd.bad_digest":     {"il file scaricato non corrisponde all'impronta della release: aggiornamento annullato", "the downloaded file does not match the digest of the release: update cancelled"},
		"upd.unzip":          {"estrazione non riuscita: %s", "extraction failed: %s"},
		"upd.no_app":         {"lo zip della release non contiene FinanceTracker.app", "the release zip does not contain FinanceTracker.app"},
		"upd.replace":        {"non riesco a sostituire %s: %w", "cannot replace %s: %w"},
		"upd.install":        {"non riesco a installare la versione nuova: %w", "cannot install the new version: %w"},
		"upd.restarting":     {"FinanceTracker si sta riavviando", "FinanceTracker is restarting"},

		// iPhone shortcut
		"doc.shortcut":      {"comando-rapido.md", "iphone-shortcut.md"},
		"doc.safety":        {"sicurezza.md", "safety.md"},
		"bot.channel_title": {"Spese FinanceTracker", "FinanceTracker expenses"},
		"bot.connected":     {"Comando rapido collegato: le spese dall'iPhone arriveranno qui.", "Shortcut connected: the expenses from the iPhone will arrive here."},
		"bot.cannot_write":  {"il bot è nella chat ma non riesce a scriverci (%v): controlla che sia amministratore", "the bot is in the chat but cannot write there (%v): check that it is an admin"},
	})
}

func init() {
	add(map[string][2]string{
		// web server (browser version)
		"web.already_open":   {"FinanceTracker è già aperto:", "FinanceTracker is already open:"},
		"web.cannot_start":   {"Non riesco ad avviare il server:", "Cannot start the server:"},
		"web.open_at":        {"FinanceTracker è aperto nel browser:", "FinanceTracker is open in the browser:"},
		"web.keep_open":      {"Lascia aperta questa finestra mentre usi l'app; chiudila per spegnerla.", "Keep this window open while you use the app; close it to shut it down."},
		"web.unknown_action": {"azione sconosciuta", "unknown action"},
		"web.bad_arguments":  {"argomenti non validi", "invalid arguments"},
		"web.bad_argument":   {"argomento non valido: %s", "invalid argument: %s"},
		"web.internal":       {"errore interno: %s", "internal error: %s"},
	})
}
