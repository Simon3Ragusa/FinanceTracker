<script lang="ts">
  import { Plus, Trash2 } from '@lucide/svelte'
  import { saveFixedCosts } from '../../lib/api'
  import { app, run } from '../../lib/state.svelte'
  import { euro, amountField, parseAmount, decimalSep } from '../../lib/format'
  import { t } from '../../lib/i18n.svelte'
  import { EXPENSE } from '../../lib/types'
  import Toggle from '../../lib/components/Toggle.svelte'

  interface Row { id: string; description: string; category: string; amount: string; day: number; from: string; to: string; active: boolean }
  const fromData = (): Row[] => app.data!.fixed_costs.map((c) => ({ ...c, amount: amountField(c.amount) }))

  let rows = $state<Row[]>(fromData())
  let busy = $state(false)
  const expenses = $derived(app.data!.categories.filter((c) => c.type === EXPENSE))
  const changed = $derived(JSON.stringify(rows) !== JSON.stringify(fromData()))
  const invalid = (r: Row) => !r.description.trim() || !r.category || !(parseAmount(r.amount) > 0) || r.day < 1 || r.day > 31 || (!!r.from && !!r.to && r.to < r.from)
  const valid = $derived(rows.every((r) => !invalid(r)))
  const total = $derived(rows.filter((r) => r.active).reduce((s, r) => s + (parseAmount(r.amount) || 0), 0))

  const add = () => rows.push({ id: '', description: '', category: expenses[0]?.name ?? '', amount: '', day: 1, from: app.data!.today.slice(0, 7), to: '', active: true })

  async function save() {
    busy = true
    const r = await run(() => saveFixedCosts(rows.map((r) => ({ ...r, description: r.description.trim(), amount: parseAmount(r.amount) }))),
      () => t('fix.saved'))
    if (r.ok) rows = fromData()
    busy = false
  }
</script>

<div class="flex items-start justify-between">
  <div>
    <h2 class="text-[15px] font-semibold">{t('st.fixed')}</h2>
    <p class="mt-0.5 text-[13px] text-muted">{t('fix.subtitle')} <span class="num font-medium text-fg-2">{t('fix.active_total', euro(total))}</span></p>
  </div>
  <button class="btn btn-small" onclick={add}><Plus size={14} /> {t('fix.new')}</button>
</div>

<div class="mt-4 flex flex-col gap-2">
  {#each rows as r, i (i)}
    <div class="rounded-xl border p-3 {invalid(r) && (r.description || r.amount) ? 'border-neg/60' : 'border-line'} {r.active ? '' : 'opacity-60'}">
      <div class="flex items-center gap-2">
        <input class="field flex-1 py-1.5" bind:value={r.description} placeholder={t('fix.description')} />
        <select class="field w-40! py-1.5 text-[13px]" bind:value={r.category}>
          {#each expenses as c (c.name)}<option value={c.name}>{c.name}</option>{/each}
        </select>
        <div class="relative w-28"><input class="field num py-1.5 pr-6 text-right" bind:value={r.amount} placeholder={`0${decimalSep()}00`} inputmode="decimal" />
          <span class="absolute top-1/2 right-2.5 -translate-y-1/2 text-sm text-muted">€</span></div>
        <button class="rounded p-1.5 text-muted hover:text-neg" onclick={() => rows.splice(i, 1)} aria-label={t('common.delete')}><Trash2 size={15} /></button>
      </div>
      <div class="mt-2 flex items-center gap-4 text-[13px] text-fg-2">
        <label class="flex items-center gap-1.5">{t('fix.on_day')} <input type="number" min="1" max="31" class="field num w-16! py-1 text-right" bind:value={r.day} /></label>
        <label class="flex items-center gap-1.5">{t('fix.from')} <input type="month" class="field w-40! py-1" bind:value={r.from} /></label>
        <label class="flex items-center gap-1.5">{t('fix.to')} <input type="month" class="field w-40! py-1" bind:value={r.to} /></label>
        <div class="ml-auto"><Toggle bind:on={r.active} label={t('fix.active')} /></div>
      </div>
    </div>
  {:else}
    <p class="rounded-xl border border-dashed border-line-strong py-8 text-center text-sm text-muted">{t('fix.none')}</p>
  {/each}
</div>
<p class="hint mt-2">{t('fix.hint')}</p>

<div class="mt-4 flex justify-end gap-2 border-t border-line pt-4">
  {#if changed}<button class="btn btn-text" onclick={() => (rows = fromData())}>{t('cat.undo')}</button>{/if}
  <button class="btn btn-primary" disabled={!valid || !changed || busy} onclick={save}>{t('fix.save')}</button>
</div>
