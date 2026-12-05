// Stato condiviso dell'interfaccia (rune di Svelte 5).
import type { Dati, Movimento } from './tipi'
import { CHIARO, SCURO } from './tema'
import { caricaDati, type Aggiornamento, type EsitoAutomazioni } from './api'

export type Pagina = 'panoramica' | 'analisi' | 'previsione' | 'budget' | 'revisione' | 'impostazioni'

export type Dialogo =
  | { tipo: 'movimento'; mov?: Movimento; mese?: string }
  | { tipo: 'export'; daCapo?: boolean }
  | { tipo: 'revisione' }
  | { tipo: 'budget' }
  | { tipo: 'banca' }
  | { tipo: 'aggiornamento' }

const temaSalvato = localStorage.getItem('tema')
const scuroIniziale = temaSalvato ? temaSalvato === 'scuro' : matchMedia('(prefers-color-scheme: dark)').matches

export const ui = $state({
  pagina: 'panoramica' as Pagina,
  scuro: scuroIniziale,
  mese: '', // "YYYY-MM" selezionato in Panoramica e Budget
  dialogo: null as Dialogo | null,
  primoAvvio: false,
  sezioneImpostazioni: 'generale',
})

export const app = $state({
  dati: null as Dati | null,
  errore: '',
  automazioni: null as EsitoAutomazioni | null,
  aggiornamento: null as Aggiornamento | null,
})

export function tema() {
  return ui.scuro ? SCURO : CHIARO
}

export function applicaTema() {
  document.documentElement.classList.toggle('dark', ui.scuro)
  localStorage.setItem('tema', ui.scuro ? 'scuro' : 'chiaro')
}

export function chiaviMesi(): string[] {
  return app.dati ? Object.keys(app.dati.mesi).sort() : []
}

/** Rilegge tutti i dati dal backend; `mese` (se c'è) diventa il mese selezionato. */
export async function ricarica(mese?: string) {
  try {
    app.dati = await caricaDati()
    app.errore = ''
  } catch (e) {
    app.errore = (e as Error).message
    return
  }
  const chiavi = chiaviMesi()
  const scelto = mese ?? ui.mese
  if (scelto && chiavi.includes(scelto)) ui.mese = scelto
  else {
    const corrente = app.dati!.oggi.slice(0, 7)
    ui.mese = chiavi.includes(corrente) ? corrente : chiavi[chiavi.length - 1] ?? corrente
  }
}

// ---- notifiche in basso a destra
export interface Notifica { id: number; testo: string; tipo: 'ok' | 'errore' | 'info' }
export const notifiche = $state<Notifica[]>([])
let prossimo = 1

export function avvisa(testo: string, tipo: Notifica['tipo'] = 'ok', durata = tipo === 'errore' ? 8000 : 4000) {
  const id = prossimo++
  notifiche.push({ id, testo, tipo })
  setTimeout(() => chiudiNotifica(id), durata)
}

export function chiudiNotifica(id: number) {
  const i = notifiche.findIndex((n) => n.id === id)
  if (i >= 0) notifiche.splice(i, 1)
}

/** Esegue un'azione che modifica i dati: ricarica e avvisa; in caso di errore mostra il messaggio. */
export async function esegui<T>(azione: () => Promise<T>, messaggio?: (r: T) => string | undefined, mese?: (r: T) => string | undefined) {
  try {
    const r = await azione()
    await ricarica(mese?.(r))
    const testo = messaggio?.(r)
    if (testo) avvisa(testo)
    return { ok: true as const, r }
  } catch (e) {
    avvisa((e as Error).message, 'errore')
    return { ok: false as const }
  }
}
