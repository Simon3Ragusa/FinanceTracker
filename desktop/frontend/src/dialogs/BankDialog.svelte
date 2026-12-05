<script lang="ts">
  import { ArrowLeft, FileSpreadsheet, Landmark, LoaderCircle } from '@lucide/svelte'
  import { addFromBank, loadBankFile, compareBank, type BankComparison, type BankFile, type Mapping } from '../lib/api'
  import { app, notify, run, ui } from '../lib/state.svelte'
  import { shortDate, euro, dayMonthShort, capitalize } from '../lib/format'
  import { t, tn, type Key } from '../lib/i18n.svelte'
  import { sourceLabel } from '../lib/labels'
  import { EXPENSE, INCOME } from '../lib/types'
  import Modal from '../lib/components/Modal.svelte'

  const close = () => (ui.dialog = null)
  const d = app.data!

  type Role = 'date' | 'amount' | 'credits' | 'debits'
  let step = $state<'file' | 'columns' | 'result'>('file')
  let file = $state<BankFile | null>(null)
  let map = $state<Mapping>({ date: null, amount: null, credits: null, debits: null, description: [] })
  let twoColumns = $state(false)
  let cmp = $state<BankComparison | null>(null)
  let tab = $state<'bank' | 'recorded' | 'matched' | 'ignored'>('bank')
  let chosen = $state<Record<string, { yes: boolean; category: string; note: string }>>({})
  let busy = $state(false)

  let input = $state<HTMLInputElement>()
  async function open(e: Event) {
    const picked = (e.currentTarget as HTMLInputElement).files?.[0]
    ;(e.currentTarget as HTMLInputElement).value = ''
    if (!picked) return
    busy = true
    try {
      const f = await loadBankFile(picked)
      file = f
      map = { ...f.mapping, description: [...(f.mapping.description ?? [])] }
      twoColumns = map.amount === null && map.credits !== null
      step = 'columns'
    } catch (e) { notify((e as Error).message, 'error') }
    busy = false
  }

  const complete = $derived(map.date !== null && (twoColumns ? map.credits !== null && map.debits !== null : map.amount !== null))

  async function compare() {
    busy = true
    try {
      const m: Mapping = twoColumns ? { ...map, amount: null } : { ...map, credits: null, debits: null }
      cmp = await compareBank(m)
      chosen = Object.fromEntries(cmp.only_bank.map((x) => [x.ref, { yes: true, category: x.category, note: noteFrom(x.description) }]))
      tab = cmp.only_bank.length ? 'bank' : 'matched'
      step = 'result'
    } catch (e) { notify((e as Error).message, 'error') }
    busy = false
  }

  const noteFrom = (s: string) => capitalize(s.replace(/\s+/g, ' ').trim().toLowerCase()).slice(0, 60)
  const categoriesFor = (amount: number) => d.categories.filter((c) => c.type === (amount < 0 ? EXPENSE : INCOME))
  const toAdd = $derived(Object.entries(chosen).filter(([, v]) => v.yes))
  const withoutCategory = $derived(toAdd.some(([, v]) => !v.category))

  async function add() {
    busy = true
    const r = await run(() => addFromBank(toAdd.map(([ref, v]) => ({ ref, category: v.category, note: v.note }))),
      (n) => tn('bk.added', n))
    busy = false
    if (r.ok) close()
  }

  const selected = (col: number) => map.description.includes(col)
  const toggleDescr = (col: number) =>
    (map.description = selected(col) ? map.description.filter((c) => c !== col) : [...map.description, col].sort((a, b) => a - b))
  const colName = (h: string, i: number) => h || t('bk.column', i + 1)
  const roleOf = (i: number): Key | '' => map.date === i ? 'bk.role_date' : (!twoColumns && map.amount === i) ? 'bk.role_amount'
    : (twoColumns && map.credits === i) ? 'bk.role_credits' : (twoColumns && map.debits === i) ? 'bk.role_debits' : selected(i) ? 'bk.role_description' : ''
</script>

{#snippet columnChoice(label: string, key: Role)}
  <label>
    <span class="label">{label}</span>
    <select class="field py-1.5 text-[13px]" value={map[key] ?? ''} onchange={(e) => (map[key] = e.currentTarget.value === '' ? null : Number(e.currentTarget.value))}>
      <option value="">—</option>
      {#each file!.header as h, i (i)}<option value={i}>{colName(h, i)}</option>{/each}
    </select>
  </label>
{/snippet}

<Modal title={t('nav.bank')} width={step === 'file' ? 520 : 820} onclose={close}
  subtitle={step === 'file' ? t('bk.subtitle')
    : step === 'columns' ? `${file?.name} · ${tn('bk.rows', file?.rows ?? 0)}` : t('bk.period', shortDate(cmp!.start), shortDate(cmp!.end))}>
  {#if step === 'file'}
    <div class="flex flex-col items-center gap-4 py-6 text-center">
      <div class="flex size-14 items-center justify-center rounded-2xl bg-accent-soft text-accent"><Landmark size={26} /></div>
      <p class="max-w-sm text-sm text-fg-2">{t('bk.intro')}</p>
      <input bind:this={input} type="file" accept=".csv,.xlsx,.txt" class="hidden" onchange={open} />
      <button class="btn btn-primary" disabled={busy} onclick={() => input?.click()}>
        {#if busy}<LoaderCircle size={15} class="spin" />{:else}<FileSpreadsheet size={16} />{/if} {t('bk.choose')}
      </button>
    </div>
  {:else if step === 'columns' && file}
    <p class="mb-4 text-[13px] text-fg-2">{t('bk.columns_hint')}</p>
    <div class="grid grid-cols-4 items-end gap-3">
      {@render columnChoice(t('bk.date'), 'date')}
      {#if twoColumns}
        {@render columnChoice(t('bk.credits'), 'credits')}
        {@render columnChoice(t('bk.debits'), 'debits')}
      {:else}
        {@render columnChoice(t('bk.amount_signed'), 'amount')}
      {/if}
      <label class="flex items-center gap-2 pb-2 text-[13px] text-fg-2 {twoColumns ? '' : 'col-span-2'}">
        <input type="checkbox" bind:checked={twoColumns} class="accent-[var(--accent)]" /> {t('bk.two_columns')}
      </label>
    </div>
    <div class="mt-4">
      <span class="label">{t('bk.description')} <span class="font-normal text-muted">{t('bk.description_hint')}</span></span>
      <div class="overflow-x-auto rounded-xl border border-line">
        <table class="w-full text-left text-xs">
          <thead>
            <tr>
              {#each file.header as h, i (i)}
                {@const role = roleOf(i)}
                <th class="border-b border-line p-0 font-medium whitespace-nowrap">
                  <button class="w-full px-3 py-2 text-left transition hover:bg-surface-2 {role ? 'bg-accent-soft text-accent' : ''}" onclick={() => toggleDescr(i)}>
                    {colName(h, i)}
                    {#if role}<span class="ml-1 rounded bg-accent px-1 py-px text-[10px] text-white">{t(role)}</span>{/if}
                  </button>
                </th>
              {/each}
            </tr>
          </thead>
          <tbody>
            {#each file.preview as r, k (k)}
              <tr class="border-b border-line last:border-0">
                {#each file.header as _, i (i)}<td class="max-w-[220px] truncate px-3 py-1.5 text-fg-2">{r[i] ?? ''}</td>{/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {:else if step === 'result' && cmp}
    <div class="mb-4 grid grid-cols-4 gap-2">
      {#each [
        ['bank', t('bk.only_bank'), cmp.only_bank.length, cmp.only_bank.length ? 'text-warn' : ''],
        ['recorded', t('bk.only_recorded'), cmp.only_recorded.length, ''],
        ['matched', t('bk.matched'), cmp.matched.length, 'text-pos'],
        ['ignored', t('bk.ignored'), cmp.ignored.length, ''],
      ] as [id, name, n, cls] (id)}
        <button class="rounded-xl border px-3 py-2 text-left transition {tab === id ? 'border-accent bg-accent-soft/50' : 'border-line hover:bg-surface-2'}"
          onclick={() => (tab = id as typeof tab)}>
          <div class="text-xs text-muted">{name}</div>
          <div class="num text-lg font-semibold {cls}">{n}</div>
        </button>
      {/each}
    </div>

    {#if tab === 'bank'}
      {#if !cmp.only_bank.length}
        <p class="py-8 text-center text-sm text-muted">{t('bk.all_recorded')}</p>
      {:else}
        <p class="mb-2 text-[13px] text-fg-2">{t('bk.tick')}</p>
        <div class="divide-y divide-line">
          {#each cmp.only_bank as x (x.ref)}
            {@const s = chosen[x.ref]}
            <div class="flex items-center gap-3 py-2 {s.yes ? '' : 'opacity-50'}">
              <input type="checkbox" bind:checked={s.yes} class="size-4 accent-[var(--accent)]" />
              <span class="num w-12 shrink-0 text-xs text-muted">{dayMonthShort(x.date)}</span>
              <div class="min-w-0 flex-1">
                <input class="field py-1 text-[13px]" bind:value={s.note} disabled={!s.yes} />
                <div class="mt-0.5 truncate text-[11px] text-muted" title={x.description}>{x.description}</div>
              </div>
              <select class="field w-40! py-1 text-[13px]" bind:value={s.category} disabled={!s.yes}>
                <option value="">{t('bk.category')}</option>
                {#each categoriesFor(x.amount) as c (c.name)}<option value={c.name}>{c.name}</option>{/each}
              </select>
              <span class="num w-24 text-right text-sm font-medium {x.amount > 0 ? 'text-pos' : ''}">{euro(x.amount, true)}</span>
            </div>
          {/each}
        </div>
      {/if}
    {:else if tab === 'recorded'}
      <p class="mb-2 text-[13px] text-fg-2">{t('bk.recorded_hint', cmp.tolerance)}</p>
      <div class="divide-y divide-line">
        {#each cmp.only_recorded as m (m.ref)}
          <div class="flex items-center gap-3 py-2">
            <span class="num w-12 shrink-0 text-xs text-muted">{dayMonthShort(m.date)}</span>
            <div class="min-w-0 flex-1 truncate text-sm">{m.note || m.category} <span class="text-xs text-muted">· {m.category} · {sourceLabel(m.source)}</span></div>
            <span class="num text-sm font-medium">{euro(m.type === EXPENSE ? -m.amount : m.amount, true)}</span>
          </div>
        {:else}<p class="py-8 text-center text-sm text-muted">{t('bk.none')}</p>{/each}
      </div>
    {:else if tab === 'matched'}
      <div class="divide-y divide-line">
        {#each cmp.matched as a (a.bank.ref)}
          <div class="flex items-center gap-3 py-2">
            <span class="num w-12 shrink-0 text-xs text-muted">{dayMonthShort(a.bank.date)}</span>
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm">{a.recorded.note || a.recorded.category} <span class="text-xs text-muted">· {a.recorded.category}</span></div>
              <div class="truncate text-[11px] text-muted">{a.bank.description}</div>
            </div>
            <span class="num text-sm font-medium">{euro(a.bank.amount, true)}</span>
          </div>
        {:else}<p class="py-8 text-center text-sm text-muted">{t('bk.none')}</p>{/each}
      </div>
    {:else}
      <p class="mb-2 text-[13px] text-fg-2">{t('bk.ignored_hint')}</p>
      <div class="divide-y divide-line">
        {#each cmp.ignored as x (x.ref)}
          <div class="flex items-center gap-3 py-2">
            <span class="num w-12 shrink-0 text-xs text-muted">{dayMonthShort(x.date)}</span>
            <div class="min-w-0 flex-1 truncate text-sm">{x.description}</div>
            <span class="num text-sm font-medium">{euro(x.amount, true)}</span>
          </div>
        {:else}<p class="py-8 text-center text-sm text-muted">{t('bk.none')}</p>{/each}
      </div>
    {/if}
    {#if cmp.skipped}<p class="hint mt-3">{tn('bk.skipped', cmp.skipped)}</p>{/if}
  {/if}

  {#snippet footer()}
    {#if step !== 'file'}
      <button class="btn btn-text mr-auto -ml-2" onclick={() => (step = step === 'result' ? 'columns' : 'file')}><ArrowLeft size={15} /> {t('wz.back')}</button>
    {/if}
    <button class="btn btn-text" onclick={close}>{step === 'result' && !cmp?.only_bank.length ? t('common.close') : t('common.cancel')}</button>
    {#if step === 'columns'}
      <button class="btn btn-primary" disabled={!complete || busy} onclick={compare}>
        {#if busy}<LoaderCircle size={15} class="spin" />{/if} {t('bk.compare')}
      </button>
    {:else if step === 'result' && cmp?.only_bank.length}
      <button class="btn btn-primary" disabled={!toAdd.length || withoutCategory || busy} onclick={add}>
        {tn('bk.add_n', toAdd.length)}
      </button>
    {/if}
  {/snippet}
</Modal>
