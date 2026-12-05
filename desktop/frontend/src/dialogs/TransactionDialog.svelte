<script lang="ts">
  import { untrack } from 'svelte'
  import { TriangleAlert, Trash2 } from '@lucide/svelte'
  import { EXPENSE, INCOME, SOURCE_FIXED, type Transaction, type TxType } from '../lib/types'
  import { addTransaction, deleteTransaction, editTransaction } from '../lib/api'
  import { app, run, ui } from '../lib/state.svelte'
  import { nowISO, shortDate, euro, amountField, parseAmount, decimalSep, monthName, capitalize } from '../lib/format'
  import { t } from '../lib/i18n.svelte'
  import { sourceLabel } from '../lib/labels'
  import Modal from '../lib/components/Modal.svelte'

  // the dialog is created again at every opening: the initial values are enough
  const props: { tx?: Transaction; month?: string } = $props()
  const { tx, month } = untrack(() => ({ ...props }))
  const d = app.data!
  const close = () => (ui.dialog = null)

  // date proposed for a new transaction: now, or the last day of the month being looked at
  function initialDate(): string {
    if (tx) return tx.date
    const now = nowISO()
    const m = month ?? ui.month
    if (!m || now.startsWith(m)) return now
    const [y, mm] = m.split('-').map(Number)
    return `${m}-${String(new Date(y, mm, 0).getDate()).padStart(2, '0')}T12:00`
  }

  const initial = initialDate()
  let type = $state<TxType>(tx?.type ?? EXPENSE)
  let category = $state(tx?.category ?? '')
  let amount = $state(amountField(tx?.amount))
  let day = $state(initial.slice(0, 10))
  let hour = $state(initial.slice(11, 16) || '12:00')
  let note = $state(tx?.note ?? '')
  let busy = $state(false)
  let confirming = $state(false)

  const categories = $derived(d.categories.filter((c) => c.type === type))
  $effect(() => {
    if (!categories.some((c) => c.name === category)) category = categories[0]?.name ?? ''
  })

  const value = $derived(parseAmount(amount))
  const valid = $derived(value > 0 && !!category && /^\d{4}-\d{2}-\d{2}$/.test(day))
  const origMonth = tx?.date.slice(0, 7)
  const fixed = tx?.source === SOURCE_FIXED
  const monthChanges = $derived(!!tx && day.slice(0, 7) !== origMonth)

  // a transaction dated inside the last review is already "validated": touching it changes past accounts
  const last = d.review.checkpoints.at(-1)
  const validated = $derived(!!last && (tx ? tx.date <= last.date : false))
  const before = $derived(!!last && `${day}T${hour}` <= last.date)

  // a date far from the others (typo in the year, wrong month) would create a month by mistake: ask first
  const known = Object.keys(d.months).sort()
  const nextMonthEnd = (() => {
    const [y, m] = d.today.slice(0, 7).split('-').map(Number)
    const n = new Date(y, m + 1, 1) // first day of the month after the next one
    return `${n.getFullYear()}-${String(n.getMonth() + 1).padStart(2, '0')}`
  })()
  const unusual = $derived.by((): '' | 'future' | 'past' => {
    const m = day.slice(0, 7)
    if (fixed || m === origMonth || known.includes(m)) return ''
    if (m >= nextMonthEnd) return 'future'
    if (known.length && m < known[0]) return 'past'
    return ''
  })
  let warnedFor = $state('') // the day the warning was shown for: the next save goes ahead
  const warning = $derived(!!unusual && warnedFor === day)
  const monthLabel = $derived(`${capitalize(monthName(Number(day.slice(5, 7))))} ${day.slice(0, 4)}`)

  async function save() {
    if (!valid || busy) return
    if (unusual && warnedFor !== day) {
      warnedFor = day
      return
    }
    busy = true
    const data = { date: `${day}T${hour || '12:00'}`, category, amount: value, note }
    const r = tx
      ? await run(() => editTransaction(origMonth!, tx.ref, data), () => t('tx.updated'), () => day.slice(0, 7))
      : await run(() => addTransaction(data), () => t(type === EXPENSE ? 'tx.expense_recorded' : 'tx.income_recorded', euro(value)), () => day.slice(0, 7))
    busy = false
    if (r.ok) close()
  }

  async function remove() {
    if (!tx) return
    busy = true
    const r = await run(() => deleteTransaction(origMonth!, tx.ref),
      () => fixed ? t('tx.fixed_cancelled') : t('tx.deleted'))
    busy = false
    if (r.ok) close()
  }
</script>

<Modal title={tx ? t('tx.edit') : t('tx.new')}
  subtitle={tx ? t('tx.recorded_on', sourceLabel(tx.source), shortDate(tx.date)) : t('tx.new_hint')} onclose={close}>
  <form class="flex flex-col gap-4" onsubmit={(e) => { e.preventDefault(); save() }}>
    <div class="flex rounded-xl bg-surface-2 p-1 text-sm font-medium">
      {#each [[EXPENSE, t('type.expense')], [INCOME, t('type.income')]] as [v, name] (v)}
        <button type="button" class="flex-1 rounded-lg py-1.5 transition {type === v ? 'bg-surface shadow-card' : 'text-muted hover:text-fg'}"
          onclick={() => (type = v as TxType)}>{name}</button>
      {/each}
    </div>

    <div class="grid grid-cols-2 gap-3">
      <label>
        <span class="label">{t('tx.amount')}</span>
        <div class="relative">
          <!-- svelte-ignore a11y_autofocus -->
          <input class="field num pr-8 text-lg font-semibold" bind:value={amount} placeholder={`0${decimalSep()}00`} inputmode="decimal" autofocus />
          <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span>
        </div>
        {#if amount && !(value > 0)}<p class="hint text-neg!">{t('tx.positive')}</p>{/if}
      </label>
      <label>
        <span class="label">{t('an.category')}</span>
        <select class="field mt-px py-[9px]" bind:value={category}>
          {#each categories as c (c.name)}<option value={c.name}>{c.name}</option>{/each}
        </select>
      </label>
      <label>
        <span class="label">{t('rd.day')}</span>
        <input type="date" class="field" bind:value={day} disabled={fixed} />
      </label>
      <label>
        <span class="label">{t('rd.time')}</span>
        <input type="time" class="field" bind:value={hour} />
      </label>
    </div>

    <label>
      <span class="label">{t('rd.note')}</span>
      <input class="field" bind:value={note} placeholder={t('tx.note_example')} />
    </label>

    {#if fixed}
      <p class="hint">{t('tx.fixed_hint')}</p>
    {/if}
    {#if monthChanges}
      <p class="hint">{t('tx.other_month')}</p>
    {/if}
    {#if validated || before}
      <div class="flex gap-2.5 rounded-xl bg-warn-soft px-3.5 py-2.5 text-[13px] text-fg-2">
        <TriangleAlert size={17} class="mt-px shrink-0 text-warn" />
        <span>{t(tx ? 'tx.in_review_edit' : 'tx.in_review_add', shortDate(last!.date))}</span>
      </div>
    {/if}
    {#if warning}
      <div class="flex gap-2.5 rounded-xl bg-warn-soft px-3.5 py-2.5 text-[13px] text-fg-2" role="alert">
        <TriangleAlert size={17} class="mt-px shrink-0 text-warn" />
        <span>{t(unusual === 'future' ? 'tx.unusual_future' : 'tx.unusual_past', monthLabel)}</span>
      </div>
    {/if}
    <button type="submit" class="hidden" aria-hidden="true"></button>
  </form>

  {#snippet footer()}
    {#if tx}
      {#if confirming}
        <span class="mr-auto text-sm text-fg-2">{t('tx.really_delete')}</span>
        <button class="btn btn-text" onclick={() => (confirming = false)}>{t('tx.no')}</button>
        <button class="btn btn-danger-solid" disabled={busy} onclick={remove}>{t('common.delete')}</button>
      {:else}
        <button class="btn btn-danger mr-auto -ml-2" onclick={() => (confirming = true)}><Trash2 size={15} /> {t('common.delete')}</button>
      {/if}
    {/if}
    {#if !confirming}
      <button class="btn btn-text" onclick={close}>{t('common.cancel')}</button>
      <button class="btn btn-primary" disabled={!valid || busy} onclick={save}>{warning ? t('tx.save_anyway') : tx ? t('common.save') : t('tx.record')}</button>
    {/if}
  {/snippet}
</Modal>
