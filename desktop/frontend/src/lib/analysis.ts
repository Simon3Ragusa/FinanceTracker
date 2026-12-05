// Aggregations for the Analysis page: all computed from the transactions, in the chosen period and filters.
import { EXPENSE, SOURCE_FIXED, type Data, type Transaction } from './types'
import { monthShort } from './format'

export interface AnalysisFilter {
  from: string // "YYYY-MM"
  to: string
  categories: Set<string> // empty = all
  withFixed: boolean
  withExcluded: boolean
}

export const monthKey = (iso: string) => iso.slice(0, 7)

export function monthsBetween(data: Data, from: string, to: string): string[] {
  return Object.keys(data.months).sort().filter((k) => k >= from && k <= to)
}

/** All the transactions of the period (income included), without category filters. */
export function periodTransactions(data: Data, f: AnalysisFilter): Transaction[] {
  return monthsBetween(data, f.from, f.to).flatMap((k) => data.months[k].transactions)
}

/** Expenses that pass the filters (categories, fixed costs, categories excluded from the charts). */
export function filteredExpenses(data: Data, f: AnalysisFilter): Transaction[] {
  const excluded = new Set(data.categories.filter((c) => c.exclude_from_chart).map((c) => c.name))
  return periodTransactions(data, f).filter((m) => m.type === EXPENSE
    && (f.withFixed || m.source !== SOURCE_FIXED)
    && (f.withExcluded || !excluded.has(m.category))
    && (f.categories.size === 0 || f.categories.has(m.category)))
}

export const sum = (txs: Transaction[]) => txs.reduce((s, m) => s + m.amount, 0)

export function byKey<T extends string | number>(txs: Transaction[], key: (m: Transaction) => T): Map<T, number> {
  const out = new Map<T, number>()
  for (const m of txs) out.set(key(m), (out.get(key(m)) ?? 0) + m.amount)
  return out
}

/** Calendar days covered by the period, up to today included. */
export function periodDays(from: string, to: string, today: string): string[] {
  const out: string[] = []
  const [yt, mt] = to.split('-').map(Number)
  const end = new Date(yt, mt, 0).toISOString().slice(0, 10) < today ? new Date(yt, mt, 0) : new Date(today + 'T12:00')
  for (let d = new Date(from + '-01T12:00'); d <= end; d.setDate(d.getDate() + 1)) out.push(d.toISOString().slice(0, 10))
  return out
}

/** Short name of the month: "nov 26" / "Nov 26" */
export function shortName(k: string): string {
  const [y, m] = k.split('-').map(Number)
  return `${monthShort(m)} ${String(y).slice(2)}`
}

/** Normalised note to group the "places" where you spend (Esselunga, esselunga → esselunga). */
export const noteKey = (m: Transaction) => (m.note || m.category).trim().toLowerCase()
