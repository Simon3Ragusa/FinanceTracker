<script lang="ts">
  import { onMount } from 'svelte'
  import { CircleAlert, LoaderCircle, RotateCcw, Send, TriangleAlert } from '@lucide/svelte'
  import { confirmExport, prepareExport, type ExportPreview, type TelegramMessage } from '../lib/api'
  import { app, notify, run, ui } from '../lib/state.svelte'
  import { euro, dayMonthShort, time } from '../lib/format'
  import { t, tn } from '../lib/i18n.svelte'
  import { EXPENSE, INCOME } from '../lib/types'
  import Modal from '../lib/components/Modal.svelte'

  let { fromStart = false }: { fromStart?: boolean } = $props()
  const close = () => (ui.dialog = null)
  const d = app.data!

  let preview = $state<ExportPreview | null>(null)
  let error = $state('')
  let busy = $state(true)
  let mapping = $state<Record<string, string>>({})
  let tab = $state<'valid' | 'to_map' | 'invalid' | 'fixed'>('valid')

  async function load(all: boolean) {
    busy = true; error = ''; preview = null
    try {
      preview = await prepareExport(all)
      // a category written almost right starts on the one it looks like: the person can still change it
      mapping = Object.fromEntries(preview.to_map.map((m) => [String(m.id), m.suggestion]))
      tab = preview.to_map.length ? 'to_map' : preview.valid.length ? 'valid' : preview.fixed_costs.length ? 'fixed' : 'invalid'
    } catch (e) {
      error = (e as Error).message
    }
    busy = false
  }
  onMount(() => load(fromStart))

  const typeOf = (name: string) => d.categories.find((c) => c.name === name)?.type ?? EXPENSE
  const mapped = $derived(Object.values(mapping).filter(Boolean).length)
  const toSave = $derived(preview ? preview.valid.length + mapped + preview.fixed_costs.length : 0)
  const rejected = $derived(preview ? preview.invalid.length + preview.to_map.length - mapped : 0)
  const empty = $derived(!!preview && !preview.valid.length && !preview.to_map.length && !preview.fixed_costs.length && !preview.invalid.length)

  async function confirm() {
    busy = true
    const r = await run(() => confirmExport(mapping), (res) =>
      res.added ? (res.months.length > 1 ? tn('ex.saved_months', res.added, res.months.length) : tn('ex.saved', res.added)) : t('ex.nothing_new'),
      (res) => res.months.at(-1))
    busy = false
    if (r.ok) {
      if (r.r.warning) notify(r.r.warning, 'error')
      close()
    }
  }

  const goToSettings = () => { ui.page = 'settings'; ui.settingsSection = 'telegram'; close() }
</script>

{#snippet line(m: TelegramMessage, cat: string)}
  <div class="flex items-center gap-3 py-2">
    <span class="num w-[70px] shrink-0 text-xs text-muted">{dayMonthShort(m.date)} · {time(m.date)}</span>
    <div class="min-w-0 flex-1">
      <div class="truncate text-sm">{m.note || cat}</div>
      <div class="truncate text-xs text-muted">{cat}</div>
    </div>
    <span class="num text-sm font-medium {typeOf(cat) === INCOME ? 'text-pos' : ''} {m.warning ? 'text-warn!' : ''}">{euro(typeOf(cat) === EXPENSE ? -m.amount : m.amount, true)}</span>
  </div>
  {#if m.warning}
    <div class="-mt-1 flex items-center gap-1.5 pb-2 pl-[82px] text-xs text-warn"><TriangleAlert size={13} /> {m.warning} · «{m.text}»</div>
  {/if}
{/snippet}

<Modal title={preview?.from_start || fromStart ? t('ex.reread') : t('nav.export')}
  subtitle={t('ex.subtitle')} width={640} onclose={close}>
  {#if busy && !preview}
    <div class="flex flex-col items-center gap-3 py-12 text-sm text-muted">
      <LoaderCircle size={24} class="spin" /> {t('ex.reading')}
    </div>
  {:else if error}
    <div class="flex flex-col items-center gap-3 py-8 text-center">
      <CircleAlert size={28} class="text-neg" />
      <p class="max-w-sm text-sm text-fg-2">{error}</p>
      <div class="mt-2 flex gap-2">
        <button class="btn" onclick={goToSettings}>{t('ex.open_settings')}</button>
        <button class="btn" onclick={() => load(fromStart)}><RotateCcw size={15} /> {t('ex.retry')}</button>
      </div>
    </div>
  {:else if preview && empty}
    <div class="flex flex-col items-center gap-2 py-10 text-center">
      <Send size={26} class="text-muted" />
      <p class="text-sm font-medium">{t('ex.no_new')}</p>
      <p class="max-w-sm text-[13px] text-muted">
        {preview.already_present ? tn('ex.already', preview.already_present) : t('ex.all_done')}
      </p>
    </div>
  {:else if preview}
    {#if preview.anomalies}
      <div class="mb-3 flex items-start gap-2 rounded-xl border border-warn/30 bg-warn-soft px-3.5 py-2.5 text-[13px] text-warn">
        <TriangleAlert size={16} class="mt-px shrink-0" />
        <span>{tn('ex.anomalies', preview.anomalies)}{d.settings.log_in_chat ? ` ${t('ex.anomalies_chat')}` : ''}</span>
      </div>
    {/if}
    <div class="mb-4 grid grid-cols-4 gap-2">
      {#each [
        ['valid', t('ex.ready'), preview.valid.length, preview.valid.some((m) => m.warning) ? 'text-warn' : ''],
        ['to_map', t('ex.to_fix'), preview.to_map.length, preview.to_map.length - mapped ? 'text-warn' : ''],
        ['fixed', t('ov.fixed_costs'), preview.fixed_costs.length, ''],
        ['invalid', t('ex.rejected'), preview.invalid.length, ''],
      ] as [id, name, n, cls] (id)}
        <button class="rounded-xl border px-3 py-2 text-left transition {tab === id ? 'border-accent bg-accent-soft/50' : 'border-line hover:bg-surface-2'}"
          onclick={() => (tab = id as typeof tab)} disabled={!n}>
          <div class="text-xs text-muted">{name}</div>
          <div class="num text-lg font-semibold {cls}">{n}</div>
        </button>
      {/each}
    </div>

    <div class="divide-y divide-line">
      {#if tab === 'valid'}
        {#each preview.valid as m (m.id)}{@render line(m, m.category)}{/each}
      {:else if tab === 'to_map'}
        <p class="pb-2 text-[13px] text-fg-2">{t('ex.to_map_hint')}</p>
        {#each preview.to_map as m (m.id)}
          <div class="flex items-center gap-3 py-2">
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm"><span class="rounded bg-warn-soft px-1.5 py-px font-medium text-warn">{m.written_category}</span> {m.note}</div>
              <div class="num text-xs text-muted">{dayMonthShort(m.date)} · {time(m.date)} · {euro(m.amount)}{m.suggestion ? ` · ${t('ex.maybe', m.suggestion)}` : ''}</div>
            </div>
            <select class="field w-44! py-1.5 text-[13px]" bind:value={mapping[String(m.id)]}>
              <option value="">{t('ex.discard')}</option>
              {#each d.categories as c (c.name)}<option value={c.name}>{c.name}{c.type === INCOME ? ` (${t('ex.income_short')})` : ''}</option>{/each}
            </select>
          </div>
        {/each}
      {:else if tab === 'fixed'}
        <p class="pb-2 text-[13px] text-fg-2">{t('ex.fixed_hint')}</p>
        {#each preview.fixed_costs as m (m.ref)}
          <div class="flex items-center gap-3 py-2">
            <span class="num w-[70px] shrink-0 text-xs text-muted">{dayMonthShort(m.date)}</span>
            <div class="min-w-0 flex-1 truncate text-sm">{m.note || m.category} <span class="text-xs text-muted">· {m.category}</span></div>
            <span class="num text-sm font-medium">{euro(-m.amount, true)}</span>
          </div>
        {/each}
      {:else}
        <p class="pb-2 text-[13px] text-fg-2">{t('ex.invalid_hint')}{d.settings.mark_exported ? t('ex.invalid_marked') : ''}.</p>
        {#each preview.invalid as m (m.id)}
          <div class="py-2">
            <div class="truncate text-sm">{m.text}</div>
            <div class="text-xs text-muted">{dayMonthShort(m.date)} · {m.error}</div>
          </div>
        {/each}
      {/if}
    </div>
    {#if preview.already_present}
      <p class="hint mt-3">{tn('ex.skipped', preview.already_present)}</p>
    {/if}
  {/if}

  {#snippet footer()}
    {#if !error && !fromStart && preview && !preview.from_start}
      <button class="btn btn-text mr-auto -ml-2 text-[13px]" disabled={busy} onclick={() => load(true)}
        title={t('ex.reread_hint')}>
        <RotateCcw size={14} /> {t('ex.reread')}
      </button>
    {/if}
    <button class="btn btn-text" onclick={close}>{empty || error ? t('common.close') : t('common.cancel')}</button>
    {#if preview && !empty}
      <button class="btn btn-primary" disabled={busy} onclick={confirm}>
        {#if busy}<LoaderCircle size={15} class="spin" />{/if}
        {tn('ex.save_n', toSave)}{rejected ? ` · ${t('ex.discard_n', rejected)}` : ''}
      </button>
    {/if}
  {/snippet}
</Modal>
