const EUR = new Intl.NumberFormat('it-IT', { style: 'currency', currency: 'EUR', useGrouping: 'always' })
const EUR0 = new Intl.NumberFormat('it-IT', { style: 'currency', currency: 'EUR', maximumFractionDigits: 0, useGrouping: 'always' })

const meno = (s: string) => s.replace('-', '−')

/** 1.234,56 € — con `segno` mette sempre + o −. */
export function euro(v: number, segno = false): string {
  const s = meno(EUR.format(v))
  return segno && v > 0 ? '+' + s : s
}

/** 1.235 € (senza decimali, per assi e numeri grandi approssimati). */
export const euro0 = (v: number) => meno(EUR0.format(v))

/** Separa parte intera e decimali per mostrare i centesimi più piccoli. */
export function euroDiviso(v: number): { intero: string; decimali: string } {
  const s = meno(EUR.format(v)).replace(/\s?€/, '')
  const [intero, decimali = '00'] = s.split(',')
  return { intero, decimali }
}

export const percento = (v: number) => `${Math.round(v * 100)}%`

export const GIORNI = ['domenica', 'lunedì', 'martedì', 'mercoledì', 'giovedì', 'venerdì', 'sabato']
export const MESI = ['gennaio', 'febbraio', 'marzo', 'aprile', 'maggio', 'giugno', 'luglio', 'agosto',
  'settembre', 'ottobre', 'novembre', 'dicembre']

export const data = (iso: string) => new Date(iso.length === 10 ? iso + 'T12:00' : iso)

/** "24 novembre" */
export const giornoMese = (iso: string) => { const d = data(iso); return `${d.getDate()} ${MESI[d.getMonth()]}` }
/** "24 nov" */
export const giornoMeseBreve = (iso: string) => { const d = data(iso); return `${d.getDate()} ${MESI[d.getMonth()].slice(0, 3)}` }
/** "martedì 24 novembre" */
export const giornoCompleto = (iso: string) => { const d = data(iso); return `${GIORNI[d.getDay()]} ${giornoMese(iso)}` }
/** "24/11/2026" */
export const dataBreve = (iso: string) => data(iso).toLocaleDateString('it-IT')
export const ora = (iso: string) => iso.slice(11, 16)
export const maiuscola = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)

/** Legge un importo scritto dall'utente ("12,50", "1.234,5", "12.5"); NaN se non valido. */
export function leggiImporto(s: string): number {
  let t = String(s ?? '').trim().replace(/[€\s]/g, '')
  if (!t) return NaN
  if (t.includes(',')) t = t.replace(/\./g, '').replace(',', '.')
  return /^-?\d+(\.\d+)?$/.test(t) ? Number(t) : NaN
}

/** Importo nel formato dei campi di testo: "12,5" → "12,50" ("" se zero e `vuotoSeZero`). */
export const importoCampo = (v: number | null | undefined, vuotoSeZero = false) =>
  v == null || (vuotoSeZero && !v) ? '' : v.toFixed(2).replace('.', ',')

/** Data e ora locali correnti in "YYYY-MM-DDTHH:MM". */
export function adessoISO(): string {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`
}
