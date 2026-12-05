// Aggregazioni per la pagina Analisi: tutte calcolate dai movimenti, nel periodo e con i filtri scelti.
import type { Dati, Movimento } from './tipi'

export interface FiltroAnalisi {
  da: string // "YYYY-MM"
  a: string
  categorie: Set<string> // vuoto = tutte
  conFissi: boolean
  conEscluse: boolean
}

export const chiaveMese = (iso: string) => iso.slice(0, 7)

export function mesiTra(dati: Dati, da: string, a: string): string[] {
  return Object.keys(dati.mesi).sort().filter((k) => k >= da && k <= a)
}

/** Tutti i movimenti del periodo (entrate comprese), senza filtri di categoria. */
export function movimentiPeriodo(dati: Dati, f: FiltroAnalisi): Movimento[] {
  return mesiTra(dati, f.da, f.a).flatMap((k) => dati.mesi[k].movimenti)
}

/** Spese che passano i filtri (categorie, costi fissi, categorie escluse dai grafici). */
export function speseFiltrate(dati: Dati, f: FiltroAnalisi): Movimento[] {
  const escluse = new Set(dati.categorie.filter((c) => c.escludi_grafico).map((c) => c.nome))
  return movimentiPeriodo(dati, f).filter((m) => m.tipo === 'Spesa'
    && (f.conFissi || m.fonte !== 'Costo fisso')
    && (f.conEscluse || !escluse.has(m.categoria))
    && (f.categorie.size === 0 || f.categorie.has(m.categoria)))
}

export const somma = (movs: Movimento[]) => movs.reduce((s, m) => s + m.importo, 0)

export function perChiave<T extends string | number>(movs: Movimento[], chiave: (m: Movimento) => T): Map<T, number> {
  const out = new Map<T, number>()
  for (const m of movs) out.set(chiave(m), (out.get(chiave(m)) ?? 0) + m.importo)
  return out
}

/** Giorni del calendario coperti dal periodo, fino a oggi compreso. */
export function giorniPeriodo(da: string, a: string, oggi: string): string[] {
  const out: string[] = []
  const [ya, ma] = a.split('-').map(Number)
  const fine = new Date(ya, ma, 0).toISOString().slice(0, 10) < oggi ? new Date(ya, ma, 0) : new Date(oggi + 'T12:00')
  for (let d = new Date(da + '-01T12:00'); d <= fine; d.setDate(d.getDate() + 1)) out.push(d.toISOString().slice(0, 10))
  return out
}

/** Nome breve del mese: "nov 26" */
export function nomeBreve(k: string): string {
  const [y, m] = k.split('-').map(Number)
  return `${['gen', 'feb', 'mar', 'apr', 'mag', 'giu', 'lug', 'ago', 'set', 'ott', 'nov', 'dic'][m - 1]} ${String(y).slice(2)}`
}

/** Nota normalizzata per raggruppare i "posti" dove spendi (Esselunga, esselunga → esselunga). */
export const chiaveNota = (m: Movimento) => (m.note || m.categoria).trim().toLowerCase()
