<script lang="ts">
  import { Pencil } from '@lucide/svelte'
  import { app, ui } from '../lib/state.svelte'
  import { categoryColor, categoryColors } from '../lib/categories'
  import { euro, percent } from '../lib/format'
  import { t } from '../lib/i18n.svelte'
  import CategoryIcon from '../lib/components/CategoryIcon.svelte'
  import MonthPicker from '../lib/components/MonthPicker.svelte'
  import { TOTAL_EXPENSES, type BudgetLine } from '../lib/types'

  const d = $derived(app.data!)
  const m = $derived(d.months[ui.month])
  const colors = $derived(categoryColors(d.categories))
  const threshold = $derived(d.budget.alert_threshold / 100)
  const edit = () => (ui.dialog = { kind: 'budget' })

  const total = $derived(m.budget.find((v) => v.name === TOTAL_EXPENSES))
  const lines = $derived(m.budget.filter((v) => v.name !== TOTAL_EXPENSES))

  // for the current month: how far into the month we are
  const progress = $derived.by(() => {
    const [year, month] = ui.month.split('-').map(Number)
    const nDays = new Date(year, month, 0).getDate()
    if (ui.month !== d.today.slice(0, 7)) return { share: 1, day: nDays, nDays, current: false }
    const day = Number(d.today.slice(8, 10))
    return { share: day / nDays, day, nDays, current: true }
  })

  const status = (v: BudgetLine) => v.over ? 'neg' : v.ratio >= threshold ? 'warn' : 'pos'
  const statusText = (v: BudgetLine) => v.over ? t('bu.over_by', euro(-v.remaining)) : t('bu.left', euro(v.remaining))
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-center justify-between">
    <MonthPicker />
    <button class="flex items-center gap-2 rounded-xl border border-line bg-surface px-3.5 py-2 text-sm font-medium shadow-card transition hover:bg-surface-2" onclick={edit}>
      <Pencil size={15} /> {t('bu.edit')}
    </button>
  </header>

  {#if m.budget.length === 0}
    <div class="rounded-2xl border border-dashed border-line-strong p-12 text-center">
      <p class="font-medium">{t('bu.none')}</p>
      <p class="mt-1 text-sm text-muted">{t('bu.none_hint')}</p>
      <button class="btn btn-primary mt-4" onclick={edit}>{t('bu.set')}</button>
    </div>
  {:else}
    {#if total}
      {@const s = status(total)}
      <section class="rounded-2xl border border-line bg-surface p-6 shadow-card">
        <div class="flex items-start justify-between">
          <div>
            <div class="text-sm text-fg-2">{t('bu.month_budget')}</div>
            <div class="mt-1 flex items-baseline gap-2">
              <span class="num text-[40px] leading-none font-semibold tracking-tight">{euro(total.spent)}</span>
              <span class="num text-lg text-muted">{t('bu.of', euro(total.budget))}</span>
            </div>
          </div>
          <div class="text-right">
            <div class="num text-2xl font-semibold text-{s}">{statusText(total)}</div>
            {#if progress.current}
              <div class="mt-1 text-xs text-muted">
                {t('bu.per_day_left', euro(Math.max(0, total.remaining) / Math.max(1, progress.nDays - progress.day + 1)))}
              </div>
            {/if}
          </div>
        </div>
        <div class="relative mt-5 h-3 overflow-hidden rounded-full bg-surface-2">
          <div class="h-full rounded-full bg-{s}" style="width:{Math.min(100, total.ratio * 100)}%"></div>
        </div>
        {#if progress.current}
          <div class="relative mt-1 h-4 text-[11px] text-muted">
            <span class="absolute -translate-x-1/2" style="left:{progress.share * 100}%">▲ {t('fc.today')}</span>
          </div>
        {/if}
        <div class="mt-2 flex justify-between text-xs text-muted">
          <span>{t('bu.used', percent(total.ratio))}</span>
          {#if total.carry_in}<span>{t('bu.includes_carry', euro(total.carry_in, true))}</span>{/if}
        </div>
      </section>
    {/if}

    <section class="grid grid-cols-3 gap-4">
      {#each lines as v (v.name)}
        {@const s = status(v)}
        <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
          <div class="flex items-center gap-3">
            <CategoryIcon name={v.name} color={categoryColor(colors, v.name)} />
            <div class="flex-1">
              <div class="text-sm font-medium">{v.name}</div>
              <div class="num text-xs text-muted">{euro(v.spent)} {t('bu.of', euro(v.budget))}</div>
            </div>
            <span class="num rounded-full px-2 py-0.5 text-xs font-medium bg-{s}-soft text-{s}">{percent(v.ratio)}</span>
          </div>
          <div class="mt-4 h-2 overflow-hidden rounded-full bg-surface-2">
            <div class="h-full rounded-full bg-{s}" style="width:{Math.min(100, v.ratio * 100)}%"></div>
          </div>
          <div class="mt-2 flex justify-between text-xs">
            <span class="num text-{s === 'pos' ? 'muted' : s}">{statusText(v)}</span>
            {#if v.carry_in}<span class="num text-muted">{t('bu.carried', euro(v.carry_in, true))}</span>{/if}
          </div>
        </div>
      {/each}
    </section>
    <p class="text-xs text-muted">
      {t('bu.alert_at', d.budget.alert_threshold)}{d.budget.carry_over ? ` · ${t('bu.carry_note')}` : ''}.
    </p>
  {/if}
</div>
