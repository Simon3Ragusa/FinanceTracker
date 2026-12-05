<script lang="ts">
  import { CircleCheck, CircleAlert, Plus, Trash2 } from '@lucide/svelte'
  import { app, run, ui } from '../lib/state.svelte'
  import { deleteCheckpoint } from '../lib/api'
  import { categoryColors } from '../lib/categories'
  import { shortDate, euro, dayMonth, time } from '../lib/format'
  import { t, tn } from '../lib/i18n.svelte'
  import { EXPENSE, INCOME } from '../lib/types'
  import TransactionList from '../lib/components/TransactionList.svelte'

  const d = $derived(app.data!)
  const r = $derived(d.review)
  const colors = $derived(categoryColors(d.categories))
  const history = $derived([...r.checkpoints].reverse())
  const last = $derived(history[0])
  const daysSince = $derived(last ? Math.floor((Date.parse(d.today) - Date.parse(last.date.slice(0, 10))) / 864e5) : null)
  const expenses = $derived(r.pending.filter((m) => m.type === EXPENSE).reduce((s, m) => s + m.amount, 0))
  const income = $derived(r.pending.filter((m) => m.type === INCOME).reduce((s, m) => s + m.amount, 0))
  const adjustments = $derived(r.checkpoints.reduce((s, c) => s + c.adjustment, 0))

  let toDelete = $state<string | null>(null)
  let alsoAdjustment = $state(true)
  async function remove(id: string, withAdjustment: boolean) {
    const res = await run(() => deleteCheckpoint(id, withAdjustment), () => t('rv.deleted'))
    if (res.ok) toDelete = null
  }
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-end justify-between">
    <div>
      <h1 class="text-[22px] font-semibold tracking-tight">{t('nav.review')}</h1>
      <p class="text-sm text-muted">{t('rv.subtitle')}</p>
    </div>
    <button class="flex items-center gap-2 rounded-xl bg-fg px-3.5 py-2 text-sm font-medium text-bg shadow-card transition hover:opacity-90"
      onclick={() => (ui.dialog = { kind: 'review' })}>
      <Plus size={16} /> {t('rv.new')}
    </button>
  </header>

  <section class="grid grid-cols-4 gap-4">
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="text-sm text-fg-2">{t('rv.last')}</div>
      <div class="mt-1 text-2xl font-semibold">{last ? dayMonth(last.date) : t('rv.none_short')}</div>
      <div class="mt-1 text-xs text-muted">{last ? `${tn('rv.days_ago', daysSince ?? 0)} · ${t('rv.actual', euro(last.actual_balance))}` : t('rv.from_initial', shortDate(r.start))}</div>
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="text-sm text-fg-2">{t('rv.estimated_today')}</div>
      <div class="num mt-1 text-2xl font-semibold">{euro(d.estimated_balance_today)}</div>
      <div class="mt-1 text-xs text-muted">{t('rv.from_recorded')}</div>
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="text-sm text-fg-2">{t('rv.to_review')}</div>
      <div class="mt-1 text-2xl font-semibold {r.pending.length ? 'text-warn' : 'text-pos'}">
        {tn('ov.n_transactions', r.pending.length)}
      </div>
      <div class="num mt-1 text-xs text-muted">{euro(-expenses)} · {euro(income, true)}</div>
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="text-sm text-fg-2">{t('rv.differences')}</div>
      <div class="num mt-1 text-2xl font-semibold {adjustments < 0 ? 'text-neg' : adjustments > 0 ? 'text-pos' : ''}">{euro(adjustments, true)}</div>
      <div class="mt-1 text-xs text-muted">{tn('rv.in_reviews', r.checkpoints.filter((c) => c.adjustment).length)}</div>
    </div>
  </section>

  <section class="grid grid-cols-12 gap-4">
    <div class="col-span-7 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">{t('rv.pending')}</h2>
      <p class="text-xs text-muted">{t('rv.recorded_after', shortDate(r.start), time(r.start))}</p>
      <div class="max-h-[520px] overflow-y-auto pr-1">
        <TransactionList transactions={r.pending} {colors} empty={t('rv.all_reviewed')}
          onpick={(m) => (ui.dialog = { kind: 'transaction', tx: m })} />
      </div>
    </div>

    <div class="col-span-5 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="mb-3 text-[15px] font-semibold">{t('rv.history')}</h2>
      <ol class="relative flex flex-col gap-1 border-l border-line pl-5">
        {#each history as c (c.id)}
          {@const diff = +(c.actual_balance - c.estimated_balance).toFixed(2)}
          <li class="group relative rounded-xl p-3 transition hover:bg-surface-2">
            <span class="absolute top-4 -left-[27px] grid size-3.5 place-items-center rounded-full bg-surface">
              {#if c.drift}<CircleAlert size={14} class="text-warn" />{:else}<CircleCheck size={14} class="text-pos" />{/if}
            </span>
            <div class="flex items-baseline justify-between">
              <span class="text-sm font-medium">{dayMonth(c.date)} <span class="font-normal text-muted">· {time(c.date)}</span></span>
              <span class="flex items-center gap-2">
                <button class="text-muted opacity-0 transition group-hover:opacity-100 hover:text-neg" aria-label={t('rv.delete_label')}
                  onclick={() => { toDelete = c.id; alsoAdjustment = true }}><Trash2 size={14} /></button>
                <span class="num text-sm font-medium">{euro(c.actual_balance)}</span>
              </span>
            </div>
            <div class="mt-0.5 flex justify-between text-xs text-muted">
              <span class="num">{tn('ov.n_transactions', c.n_transactions)} · {euro(-c.expenses)} · {euro(c.income, true)}</span>
              {#if diff}
                <span class="num {diff < 0 ? 'text-neg' : 'text-pos'}">{euro(diff, true)}{c.adjustment ? ` ${t('rv.booked')}` : ''}</span>
              {:else}<span>{t('rv.consistent')}</span>{/if}
            </div>
            {#if c.note}<div class="mt-1 text-xs text-fg-2">“{c.note}”</div>{/if}
            {#if c.drift}
              <div class="mt-1 text-xs text-warn">{t('rv.drift', euro(c.drift, true))}</div>
            {/if}
            {#if toDelete === c.id}
              <div class="mt-2 flex flex-col gap-2 rounded-lg border border-line bg-surface p-3 text-[13px]">
                <span>{t('rv.confirm_delete')}</span>
                {#if c.adjustment_ref}
                  <label class="flex items-center gap-2 text-fg-2">
                    <input type="checkbox" bind:checked={alsoAdjustment} class="accent-[var(--accent)]" />
                    {t('rv.also_adjustment', euro(c.adjustment, true))}
                  </label>
                {/if}
                <div class="flex justify-end gap-2">
                  <button class="btn btn-text btn-small" onclick={() => (toDelete = null)}>{t('common.cancel')}</button>
                  <button class="btn btn-danger-solid btn-small" onclick={() => remove(c.id, !!c.adjustment_ref && alsoAdjustment)}>{t('common.delete')}</button>
                </div>
              </div>
            {/if}
          </li>
        {:else}
          <li class="py-6 text-sm text-muted">{t('rv.none_yet')}</li>
        {/each}
      </ol>
    </div>
  </section>
</div>
