// Accesso ai dati e alle azioni. Tre modi:
// - "finestra": app Wails, chiama il backend Go con window.go.main.App.*
// - "web": versione server (web.go), aperta nel browser; stesse funzioni via POST /api/<Metodo>
// - "anteprima": `npm run dev`, solo per il design, con la fotografia dei dati FINTI; niente azioni.
import type { Categoria, Checkpoint, CostoFisso, Dati, Movimento } from './tipi'

type Backend = Record<string, (...a: unknown[]) => Promise<any>>
export type Modo = 'finestra' | 'web' | 'anteprima'
let modoAttivo: Modo = (window as any).go?.main?.App ? 'finestra' : 'anteprima'

const web: Backend = new Proxy({}, {
  get: (_, nome: string) => async (...args: unknown[]) => {
    let r: Response
    try {
      r = await fetch(`/api/${nome}`, {
        method: 'POST', headers: { 'Content-Type': 'application/json', 'X-FinanceTracker': '1' }, body: JSON.stringify(args),
      })
    } catch {
      throw new Error('FinanceTracker non risponde: hai chiuso la finestra del Terminale? Riaprila dal collegamento sul desktop.')
    }
    const j = await r.json().catch(() => ({ errore: `errore ${r.status}` }))
    if (j.errore) throw new Error(j.errore)
    return j.risultato
  },
})

/** Capisce in che modo gira l'interfaccia: va chiamata all'avvio, prima di tutto il resto. */
export async function prepara(): Promise<Modo> {
  if (modoAttivo === 'finestra') return modoAttivo
  try {
    const r = await fetch('/api/Info', { method: 'POST', headers: { 'X-FinanceTracker': '1' }, body: '[]' })
    if (r.ok && (await r.json()).risultato) modoAttivo = 'web'
  } catch { /* anteprima */ }
  return modoAttivo
}

export const modo = () => modoAttivo

function backend(): Backend | null {
  if (modoAttivo === 'finestra') return (window as any).go.main.App
  return modoAttivo === 'web' ? web : null
}

export const inApp = () => backend() !== null

async function chiama<T>(nome: string, ...args: unknown[]): Promise<T> {
  const b = backend()
  if (!b) throw new Error('Disponibile solo nell’app: qui stai guardando l’anteprima con i dati finti.')
  try {
    return await b[nome](...args)
  } catch (e) {
    const msg = typeof e === 'string' ? e : e instanceof Error ? e.message : String(e)
    throw new Error(msg.charAt(0).toUpperCase() + msg.slice(1))
  }
}

export async function caricaDati(): Promise<Dati> {
  if (inApp()) return chiama('Dati')
  const { default: fotografia } = await import('./mock/snapshot.json')
  return structuredClone(fotografia) as unknown as Dati
}

export interface Info { cartella: string; estratti: string; primo_avvio: boolean; versione: string }
export const info = (): Promise<Info> => inApp() ? chiama('Info')
  : Promise.resolve({ cartella: '(anteprima)', estratti: '(anteprima)', primo_avvio: new URLSearchParams(location.search).has('wizard'), versione: 'anteprima' })

// ---- movimenti
export interface MovimentoIn { data: string; categoria: string; importo: number; note: string }
export const aggiungiMovimento = (m: MovimentoIn) => chiama<string>('AggiungiMovimento', m)
export const modificaMovimento = (mese: string, rif: string, m: MovimentoIn) => chiama<string>('ModificaMovimento', mese, rif, m)
export const eliminaMovimento = (mese: string, rif: string) => chiama<void>('EliminaMovimento', mese, rif)
export const applicaCostiFissi = (mese: string) => chiama<number>('ApplicaCostiFissi', mese)

// ---- revisione
export const saldoAl = (quando: string) => inApp() ? chiama<number | null>('SaldoAl', quando) : Promise.resolve(null)
export const creaCheckpoint = (quando: string, saldo: number, contabilizza: boolean, note: string) =>
  chiama<Checkpoint>('CreaCheckpoint', quando, saldo, contabilizza, note)
export const eliminaCheckpoint = (id: string, eliminaRettifica: boolean) => chiama<void>('EliminaCheckpoint', id, eliminaRettifica)

// ---- configurazione
export type BudgetIn = Dati['budget']
export const salvaBudget = (b: BudgetIn) => chiama<void>('SalvaBudget', b)
export const medieBudget = () => inApp() ? chiama<{ medie: Record<string, number>; mesi: number }>('MedieBudget')
  : Promise.resolve({ medie: {}, mesi: 0 })
export const salvaCategorie = (c: Categoria[], rinomina: Record<string, string>) => chiama<void>('SalvaCategorie', c, rinomina)
export const salvaCostiFissi = (c: CostoFisso[]) => chiama<void>('SalvaCostiFissi', c)
export interface ImpostazioniIn {
  saldo_iniziale: number; saldo_iniziale_data: string; output_dir: string
  segna_esportati: boolean; log_in_chat: boolean; comandi_chat: boolean; report_mensile: boolean
  promemoria_revisione_giorni: number; giorno_stipendio: number; categoria_stipendio: string
  obiettivo_risparmio: number; soglia_straordinaria: number
}
export const salvaImpostazioni = (s: ImpostazioniIn) => chiama<void>('SalvaImpostazioni', s)
export const scegliCartellaEstratti = () => chiama<string>('ScegliCartellaEstratti')
export const completaConfigurazione = (c: { impostazioni: ImpostazioniIn; categorie: Categoria[]; costi_fissi: CostoFisso[]; budget: BudgetIn }) =>
  chiama<void>('CompletaConfigurazione', c)

// ---- Telegram
export interface StatoTelegram { configurato: boolean; collegato: boolean; utente: string; chat: string; errore: string }
export interface ChatTelegram { id: number; nome: string; tipo: string }
export const telegramStato = () => inApp() ? chiama<StatoTelegram>('TelegramStato')
  : Promise.resolve({ configurato: false, collegato: false, utente: '', chat: '', errore: '' })
export const salvaCredenzialiTelegram = (id: string, hash: string) => chiama<void>('SalvaCredenzialiTelegram', id, hash)
export const telegramInviaCodice = (tel: string) => chiama<void>('TelegramInviaCodice', tel)
export const telegramAccedi = (codice: string) => chiama<boolean>('TelegramAccedi', codice)
export const telegramPassword = (pw: string) => chiama<void>('TelegramPassword', pw)
export const telegramElencoChat = () => chiama<ChatTelegram[]>('TelegramElencoChat')
export const telegramScegliChat = (id: number) => chiama<void>('TelegramScegliChat', id)
export const telegramEsci = () => chiama<void>('TelegramEsci')

// ---- export
export interface MessaggioTG {
  id: number; data: string; testo: string; categoria_scritta: string; importo: number; note: string; categoria: string; errore: string
}
export interface Anteprima {
  da_capo: boolean; validi: MessaggioTG[]; da_mappare: MessaggioTG[]; invalidi: MessaggioTG[]; gia_presenti: number; costi_fissi: Movimento[]
}
export interface EsitoExport { mesi: string[]; aggiunti: number; segnati: number; avviso: string }
export const preparaExport = (daCapo: boolean) => chiama<Anteprima>('PreparaExport', daCapo)
export const confermaExport = (mappatura: Record<string, string>) => chiama<EsitoExport>('ConfermaExport', mappatura)

// ---- banca
export interface Mappatura { data: number | null; importo: number | null; entrate: number | null; uscite: number | null; descrizione: number[] }
export interface FileBanca { nome: string; header: string[]; anteprima: string[][]; righe: number; mappatura: Mappatura }
export interface MovBanca { rif: string; data: string; importo: number; descrizione: string; categoria: string }
export interface Confronto {
  inizio: string; fine: string; scartate: number; tolleranza: number
  abbinati: { banca: MovBanca; registrato: Movimento }[]; solo_banca: MovBanca[]; solo_registrati: Movimento[]; ignorati: MovBanca[]
}
/** Manda al backend il file scelto dall'utente (input type=file). */
export async function caricaFileBanca(file: File): Promise<FileBanca> {
  const byte = new Uint8Array(await file.arrayBuffer())
  let bin = ''
  for (let i = 0; i < byte.length; i += 0x8000) bin += String.fromCharCode(...byte.subarray(i, i + 0x8000))
  return chiama<FileBanca>('CaricaFileBanca', file.name, btoa(bin))
}
export const confrontaBanca = (m: Mappatura) => chiama<Confronto>('ConfrontaBanca', m)
export const aggiungiDaBanca = (scelti: { rif: string; categoria: string; note: string }[]) => chiama<number>('AggiungiDaBanca', scelti)

/** Apre un indirizzo internet nel browser (nella finestra Wails i link normali non escono dall'app). */
export function apriLink(url: string) {
  const rt = (window as any).runtime
  if (modoAttivo === 'finestra' && rt?.BrowserOpenURL) rt.BrowserOpenURL(url)
  else window.open(url, '_blank', 'noopener')
}

// ---- aggiornamenti
export interface Aggiornamento { attuale: string; ultima: string; disponibile: boolean; note: string; pagina: string; supportato: boolean }
export const controllaAggiornamento = () => chiama<Aggiornamento>('ControllaAggiornamento')
export const aggiorna = () => chiama<string>('Aggiorna')
export const riavvia = () => chiama<void>('Riavvia')
/** Versione browser: aspetta che il server riparta con la versione nuova, poi ricarica la pagina. */
export async function attendiRiavvio(versione: string) {
  for (let i = 0; i < 120; i++) {
    await new Promise((ok) => setTimeout(ok, 500))
    try {
      const r = await fetch('/api/Info', { method: 'POST', headers: { 'X-FinanceTracker': '1' }, body: '[]' })
      if (r.ok && (await r.json()).risultato?.versione === versione) { location.reload(); return }
    } catch { /* ancora spento */ }
  }
  location.reload()
}

// ---- comando rapido per iPhone
export interface ComandoRapido { configurato: boolean; bot: string; qr: string; guida: string }
export const comandoRapido = () => chiama<ComandoRapido>('ComandoRapido')
export const configuraComandoRapido = (token: string, nuovoCanale: boolean) => chiama<ComandoRapido>('ConfiguraComandoRapido', token, nuovoCanale)
export const scollegaComandoRapido = () => chiama<void>('ScollegaComandoRapido')

// ---- varie
export interface EsitoAutomazioni { quando: string; inviati: string[]; errore: string }
export const eseguiAutomazioni = () => chiama<EsitoAutomazioni | null>('EseguiAutomazioni')
export const inviaReport = (mese: string) => chiama<void>('InviaReport', mese)
export const apriExcel = (mese: string) => chiama<void>('ApriExcel', mese)
export const apriCartellaEstratti = () => chiama<void>('ApriCartellaEstratti')
export const apriCartellaDati = () => chiama<void>('ApriCartellaDati')

/** Eventi dal backend (es. esito delle automazioni in chat). */
let sorgente: EventSource | null = null
export function ascolta(evento: string, f: (dati: any) => void) {
  if (modoAttivo === 'web') {
    sorgente ??= new EventSource('/api/eventi')
    sorgente.addEventListener(evento, (e) => f(JSON.parse((e as MessageEvent).data)))
    return
  }
  const rt = (window as any).runtime
  if (rt?.EventsOn) rt.EventsOn(evento, f)
}
