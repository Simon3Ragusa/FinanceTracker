// How the stored values (types and sources of the transactions) are shown in the current language.
import { t, type Key } from './i18n.svelte'

const SOURCES: Record<string, Key> = {
  'Costo fisso': 'source.fixed', Manuale: 'source.manual', Telegram: 'source.telegram', Rettifica: 'source.adjustment', Banca: 'source.bank',
}
export const sourceLabel = (s: string) => SOURCES[s] ? t(SOURCES[s]) : s
export const typeLabel = (s: string) => s === 'Spesa' ? t('type.expense') : s === 'Guadagno' ? t('type.income') : s

/** Name of a budget line (the total is a stored key). */
export const lineName = (name: string) => name === 'Totale spese' ? t('budget.total') : name
