<script lang="ts">
  import { EXPENSE, INCOME, type Transaction } from '../types'
  import { categoryColor } from '../categories'
  import { capitalize, euro, fullDay, time } from '../format'
  import { t } from '../i18n.svelte'
  import { sourceLabel } from '../labels'
  import CategoryIcon from './CategoryIcon.svelte'

  let { transactions, colors, empty = '', onpick }: {
    transactions: Transaction[]; colors: Map<string, string>; empty?: string; onpick?: (m: Transaction) => void
  } = $props()

  // grouped by day, most recent first
  const days = $derived.by(() => {
    const g = new Map<string, Transaction[]>()
    for (const m of [...transactions].sort((a, b) => b.date.localeCompare(a.date))) {
      const k = m.date.slice(0, 10)
      g.set(k, [...(g.get(k) ?? []), m])
    }
    return [...g.entries()].map(([day, txs]) => ({
      day, txs, net: txs.reduce((s, m) => s + (m.type === EXPENSE ? -m.amount : m.amount), 0),
    }))
  })
</script>

{#if days.length === 0}
  <p class="py-10 text-center text-sm text-muted">{empty || t('list.empty')}</p>
{:else}
  <div class="flex flex-col">
    {#each days as g (g.day)}
      <div class="sticky top-0 z-[1] flex items-baseline justify-between bg-surface/95 px-1 pt-4 pb-2 backdrop-blur">
        <span class="text-xs font-medium text-muted">{capitalize(fullDay(g.day))}</span>
        <span class="num text-xs text-muted">{euro(g.net, true)}</span>
      </div>
      {#each g.txs as m (m.ref)}
        <svelte:element this={onpick ? 'button' : 'div'} role={onpick ? undefined : 'listitem'}
          class="group flex w-full items-center gap-3 rounded-xl px-1 py-2 text-left transition hover:bg-surface-2"
          onclick={() => onpick?.(m)}>
          <CategoryIcon name={m.category}
            color={m.type === INCOME ? 'var(--pos)' : categoryColor(colors, m.category)} />
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="truncate text-sm font-medium">{capitalize(m.note || m.category)}</span>
              {#if m.source !== 'Telegram'}
                <span class="rounded-md bg-surface-2 px-1.5 py-px text-[11px] text-muted group-hover:bg-surface">{sourceLabel(m.source)}</span>
              {/if}
            </div>
            <div class="text-xs text-muted">{m.category}{time(m.date) !== '00:00' ? ` · ${time(m.date)}` : ''}</div>
          </div>
          <span class="num text-sm font-medium {m.type === INCOME ? 'text-pos' : ''}">
            {euro(m.type === EXPENSE ? -m.amount : m.amount, true)}
          </span>
        </svelte:element>
      {/each}
    {/each}
  </div>
{/if}
