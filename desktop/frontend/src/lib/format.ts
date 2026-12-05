// Numbers and dates in the language of the interface.
import { i18n, locale } from './i18n.svelte'

const cache = new Map<string, Intl.NumberFormat>()
function eur(decimals: boolean): Intl.NumberFormat {
  const k = locale() + decimals
  let f = cache.get(k)
  if (!f) {
    f = new Intl.NumberFormat(locale(), {
      style: 'currency', currency: 'EUR', useGrouping: 'always', ...(decimals ? {} : { maximumFractionDigits: 0 }),
    })
    cache.set(k, f)
  }
  return f
}

const minus = (s: string) => s.replace('-', '−')

/** 1.234,56 € / €1,234.56 — with `sign` always + or −. */
export function euro(v: number, sign = false): string {
  const s = minus(eur(true).format(v))
  return sign && v > 0 ? '+' + s : s
}

/** 1.235 € (no decimals, for axes and rounded big numbers). */
export const euro0 = (v: number) => minus(eur(false).format(v))

/** Splits the amount into whole part and decimals, to show the cents smaller (no currency sign). */
export function euroSplit(v: number): { whole: string; decimals: string } {
  const parts = eur(true).formatToParts(v)
  const whole = parts.filter((p) => ['minusSign', 'integer', 'group'].includes(p.type)).map((p) => p.value).join('')
  const decimals = parts.find((p) => p.type === 'fraction')?.value ?? '00'
  return { whole: minus(whole), decimals }
}

/** The decimal separator of the language ("," or "."). */
export const decimalSep = () => i18n.lang === 'it' ? ',' : '.'

export const percent = (v: number) => `${Math.round(v * 100)}%`

export const date = (iso: string) => new Date(iso.length === 10 ? iso + 'T12:00' : iso)

const fmt = (o: Intl.DateTimeFormatOptions) => (iso: string) => new Intl.DateTimeFormat(locale(), o).format(date(iso))

/** "24 novembre" / "24 November" */
export const dayMonth = fmt({ day: 'numeric', month: 'long' })
/** "24 nov" / "24 Nov" */
export const dayMonthShort = (iso: string) => fmt({ day: 'numeric', month: 'short' })(iso).replace('.', '')
/** "martedì 24 novembre" / "Tuesday 24 November" */
export const fullDay = fmt({ weekday: 'long', day: 'numeric', month: 'long' })
/** "24/11/2026" */
export const shortDate = fmt({ day: '2-digit', month: '2-digit', year: 'numeric' })
export const time = (iso: string) => iso.slice(11, 16)
export const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)

/** Name of month m (1-12): "novembre" / "November". */
export const monthName = (m: number) => new Intl.DateTimeFormat(locale(), { month: 'long' }).format(new Date(2000, m - 1, 15))
/** Short name of month m (1-12): "nov" / "Nov". */
export const monthShort = (m: number) =>
  new Intl.DateTimeFormat(locale(), { month: 'short' }).format(new Date(2000, m - 1, 15)).replace('.', '')

/**
 * Reads an amount typed by the user; NaN if not valid. Italian: "12,50", "1.234,5" (and "12.5");
 * English: "12.50", "1,234.5" (and "12,5").
 */
export function parseAmount(s: string): number {
  let v = String(s ?? '').trim().replace(/[€\s]/g, '')
  if (!v) return NaN
  if (i18n.lang === 'en' && (v.includes('.') || /,\d{3}$/.test(v))) v = v.replace(/,/g, '')
  else if (v.includes(',')) v = v.replace(/\./g, '').replace(',', '.')
  return /^-?\d+(\.\d+)?$/.test(v) ? Number(v) : NaN
}

/** Amount in the format of the text fields: 12.5 → "12,50" / "12.50" ("" if zero and `emptyIfZero`). */
export const amountField = (v: number | null | undefined, emptyIfZero = false) =>
  v == null || (emptyIfZero && !v) ? '' : v.toFixed(2).replace('.', decimalSep())

/** Local date and time now, as "YYYY-MM-DDTHH:MM". */
export function nowISO(): string {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`
}

/** Name of the weekday, 0 = Monday … 6 = Sunday. */
export const weekday = (i: number, style: 'long' | 'short' | 'narrow' = 'long') =>
  new Intl.DateTimeFormat(locale(), { weekday: style }).format(new Date(2024, 0, 1 + i)).replace('.', '')
