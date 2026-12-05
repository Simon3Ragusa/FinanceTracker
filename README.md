# FinanceTracker

*[Leggi in italiano](README.it.md)*

An app to keep track of expenses and income, also written in a Telegram chat or with an iPhone shortcut.
It shows how much you can spend every day until the next salary, budgets, balance reviews and the comparison
with your bank statement. It runs on **Windows** and **Mac**, in **English** or **Italian**, and the data stays
only on your computer.

## Install

One command, once. After that the app updates itself: when a new version comes out it offers it to you.

**Mac**: open the Terminal (⌘ space, "Terminal") and paste:

```bash
curl -fsSL https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.sh | bash
```

With `| bash -s browser` you install instead the version that opens in Safari/Chrome, with `| bash -s both` both of them.

**Windows**: open PowerShell (Windows key, "PowerShell") and paste:

```powershell
irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1 | iex
```

To also get the browser version:
`& ([scriptblock]::Create((irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1))) -Browser`

At the first start a guided setup asks for the language, balance, pay day, categories and fixed expenses.
The same command also reinstalls or repairs the app: the data is not touched.

> The app is not signed with an Apple or Microsoft certificate (they cost money). That is why it is installed
> with a command instead of downloading the file from the browser: this way the system does not block it.
> The command always downloads from the [releases](https://github.com/Simon3Ragusa/FinanceTracker/releases)
> of this repository and checks their SHA-256 fingerprint.

## What it does

- **Overview**: how much you can spend today, expenses and income of the month compared with the previous one,
  expenses day by day or week by week, where the money goes, all the transactions with search and filters.
- **Analysis**: several months together: month by month, categories over time, a category × month table,
  day of the week, time of day, calendar, biggest expenses and the places where you spend most.
- **Forecast** (salary to salary): `(balance today − fixed costs still to come − goal) ÷ days to the salary`.
  The goal is to reach the salary with what you had before the previous one plus the amount *to put aside*.
  The current pace counts only variable expenses (no fixed costs, no categories excluded from the charts,
  no single expenses above the *extraordinary* threshold) and gives the expected balance at the salary.
- **Budget**: a monthly cap, overall and/or per category, with the option to carry over what is left and an
  alert in the chat when a category reaches a threshold.
- **Review**: enter the real balance of the account; the app shows the difference with its estimate and can
  record it as an adjustment. Transactions changed after a review are flagged.
- **Compare with the bank**: open the list of transactions downloaded from your bank (CSV or Excel). The app
  shows what is in the bank but not in the app (and adds it with one click) and the other way round.
- **Fixed costs**: rent, subscriptions… recorded by themselves every month on the given day.

## Telegram and iPhone (optional)

1. **Connect Telegram** (Settings → Telegram): you need an `api_id` and `api_hash`, created once on
   [my.telegram.org](https://my.telegram.org) → *API development tools*. Then sign in with your number and choose
   the chat where you write your expenses.
2. **iPhone shortcut**: create a bot with [@BotFather](https://t.me/BotFather) (`/newbot`) and paste its token in
   Settings → Telegram → *iPhone shortcut*. The app creates the expenses channel, adds the bot and shows a QR
   code. Then follow the [shortcut guide](docs/iphone-shortcut.md).

### Message format

```
Category, amount, note
```

- The category is recognised by name or alias (case does not matter): `groceries, 12.50, supermarket`.
- The sign of the amount is ignored: the category decides whether it is an expense or income.
- Decimals: `12.50` or `12,50`. With `;` as separator there is no ambiguity: `Groceries; 12,50; bread`
  (the format of the iPhone shortcut).
- Thousands: in English `1,500` and `1,500.75`; in Italian `1.500` and `1.500,75`.
- The note is optional.

**Export from Telegram** reads the new messages, shows what will be saved (with unknown categories to assign
and invalid messages) and writes them only after your confirmation. Every message has a unique reference, so it
can never be imported twice; *Read the whole chat again* recovers anything missing. If enabled, the messages
are marked with ✅ (saved) or ❌ (rejected). The chat is never emptied: it is your backup.

### Commands in the chat (while the app is open)

`/balance`, `/budget`, `/forecast`, `/month`, `/report` (previous month), `/help`, also in Italian
(`/saldo`, `/previsione`, `/mese`, `/aiuto`). The app answers with a 📒 message; messages starting with `/` or
📒 are ignored by the export. It can also send the monthly report on the first day of the month, review
reminders and budget alerts (Settings → Telegram).

## Where the data is

Mac: `~/Library/Application Support/FinanceTracker`. Windows: `%APPDATA%\FinanceTracker`.
It holds settings, monthly statements, reviews and the Telegram session, separate from the program: updating
or reinstalling does not touch it. Only your user can read it.

- **Statements**: one Excel file per month (`Statement_November2026.xlsx`, or `EstrattoConto_Novembre2026.xlsx`
  in Italian) with summary, weeks and chart. The *Transactions* sheet is the source of truth: if you fix a row
  in Excel, the app reads the change. Keep the file closed in Excel while the app saves.
- **Backup**: at every start (at most once a day) the app saves a zip of settings and statements in the
  `backup` subfolder, keeping the last 14. The Telegram session never ends up in the backups.
- **Credentials**: `api_id`/`api_hash` and the bot token are only in `settings.json`, never in the code.
  The session file gives access to your Telegram account: do not share it.

## Language

Choose it in the first setup or in Settings → General. It applies to the app, the chat messages, the new Excel
files and the categories proposed in the first setup. Existing files keep their name and are read in either
language; chat commands work in both.

## Development

You need Go, Node and the Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`).

```
cd desktop
.\dev.ps1                # app in development on a copy of the fake data (http://localhost:34115)
.\dev.ps1 -Empty         # starts from scratch, to try the first setup
go test ./...            # tests (the "golden" test compares the computations with a reference snapshot)
.\install-local.ps1      # builds on your PC and installs (to try a change before a release)
```

`devdata/` holds only **fake** data: development never uses the real one.
The interface alone, with the fake data, runs with `npm run dev` in `desktop/frontend` (`?lang=en`, `?page=analysis`,
`?wizard` and `?theme=dark` change what it shows).

**Two ways to open the app**, with the same code (`app/`) and the same data:

- **Window** (Wails, `main.go`): the normal app.
- **Browser** (`web.go`, build tag `web`): a small server on http://localhost:34560 that answers only the
  computer itself.

One copy at a time: a lock on the data folder prevents two copies from overwriting each other.

**Texts**: the backend texts are in `desktop/i18n` (`texts_*.go`), the interface ones in
`desktop/frontend/src/lib/texts`, always as an `[Italian, English]` pair; a missing translation fails the tests
or the type check.

**How a change is made**: `main` must always be ready to release.

1. Create a branch for the change (`git switch -c fix/short-name`), work and test on the fake data.
2. Push the branch and open a pull request towards `main`.
3. GitHub Actions (`.github/workflows/ci.yml`) runs type check, build, vet and tests. Merge only when it is green.
4. When `main` has enough news, publish a version (below). Version numbers: `1.1.1` for a fix, `1.2.0` for
   something new, `2.0.0` for a change that breaks something (for example a different data format).

**Publishing a version**: create a tag with the news and push it to GitHub.

```
git tag -a v1.1.0 -m "What's new: ..."
git push origin v1.1.0
```

GitHub Actions (`.github/workflows/release.yml`) builds Windows and Mac (Apple and Intel chips) and publishes the
release with the `SHA256SUMS` file. The tag message becomes the note shown in the app when it offers the update.
