// Language of the interface: every text shown goes through t('key'). The texts are in ./texts/*.ts as
// [Italian, English] pairs, so a missing translation is a type error.
import { common } from './texts/common'
import { pages } from './texts/pages'
import { dialogs } from './texts/dialogs'
import { settings } from './texts/settings'

export type Lang = 'it' | 'en'
export const LANGS: { id: Lang; name: string }[] = [{ id: 'it', name: 'Italiano' }, { id: 'en', name: 'English' }]

const texts = { ...common, ...pages, ...dialogs, ...settings }
export type Key = keyof typeof texts

/** The language of the system/browser, for a new installation. */
export const systemLang = (): Lang => (navigator.language ?? '').toLowerCase().startsWith('it') ? 'it' : 'en'

export const i18n = $state({ lang: 'it' as Lang })

/** Locale for Intl (numbers, dates): en-IE writes euros as €1,234.56 and dates as 24/11/2026. */
export const locale = () => i18n.lang === 'it' ? 'it-IT' : 'en-IE'

/** The text of `key` in the current language; {0}, {1}… are replaced by the arguments. */
export function t(key: Key, ...args: (string | number)[]): string {
  const s: string = texts[key]?.[i18n.lang === 'it' ? 0 : 1] ?? key
  return args.length ? s.replace(/\{(\d+)\}/g, (m, i) => String(args[+i] ?? m)) : s
}

/** Singular/plural: `key` has a "{n}" and two forms, "key.one" and "key.other". */
export function tn(key: string, n: number, ...args: (string | number)[]): string {
  return t(`${key}.${n === 1 ? 'one' : 'other'}` as Key, n, ...args)
}
