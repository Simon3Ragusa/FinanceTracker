import type { Key } from './i18n.svelte'

export const OUTCOME: Record<'ok' | 'tight' | 'red', { text: Key; cls: string; color: 'pos' | 'warn' | 'neg' }> = {
  ok: { text: 'outcome.ok', cls: 'bg-pos-soft text-pos', color: 'pos' },
  tight: { text: 'outcome.tight', cls: 'bg-warn-soft text-warn', color: 'warn' },
  red: { text: 'outcome.red', cls: 'bg-neg-soft text-neg', color: 'neg' },
}
