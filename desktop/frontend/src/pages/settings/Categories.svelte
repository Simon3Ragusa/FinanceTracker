<script lang="ts">
  import { ArrowDown, ArrowUp, Plus, Trash2, TriangleAlert } from '@lucide/svelte'
  import { EXPENSE, INCOME, type TxType } from '../../lib/types'
  import { saveCategories } from '../../lib/api'
  import { app, run } from '../../lib/state.svelte'
  import { categoryColor, categoryColors } from '../../lib/categories'
  import { t } from '../../lib/i18n.svelte'
  import CategoryIcon from '../../lib/components/CategoryIcon.svelte'

  interface Row { orig: string; name: string; type: TxType; aliases: string; exclude: boolean }
  const fromData = (): Row[] => app.data!.categories.map((c) => ({ orig: c.name, name: c.name, type: c.type, aliases: c.aliases.join(', '), exclude: c.exclude_from_chart }))

  let rows = $state<Row[]>(fromData())
  let busy = $state(false)
  const colors = $derived(categoryColors(app.data!.categories))

  const names = $derived(rows.map((r) => r.name.trim().toLowerCase()))
  const duplicates = $derived(new Set(names.filter((n, i) => n && names.indexOf(n) !== i)))
  const valid = $derived(rows.every((r) => r.name.trim()) && duplicates.size === 0)
  const renamed = $derived(rows.filter((r) => r.orig && r.orig !== r.name.trim()))
  const typeChanged = $derived(rows.filter((r) => r.orig && app.data!.categories.find((c) => c.name === r.orig)?.type !== r.type))
  const removed = $derived(app.data!.categories.filter((c) => !rows.some((r) => r.orig === c.name)))
  const changed = $derived(JSON.stringify(rows) !== JSON.stringify(fromData()))
  const quoted = (names: string[]) => names.map((n) => t('cat.quoted', n)).join(', ')

  const move = (i: number, d: number) => { const [r] = rows.splice(i, 1); rows.splice(i + d, 0, r) }
  const add = () => rows.push({ orig: '', name: '', type: EXPENSE, aliases: '', exclude: false })

  async function save() {
    busy = true
    const rename = Object.fromEntries(renamed.map((r) => [r.orig, r.name.trim()]))
    const r = await run(() => saveCategories(rows.map((r) => ({
      name: r.name.trim(), type: r.type, exclude_from_chart: r.exclude,
      aliases: r.aliases.split(',').map((a) => a.trim()).filter(Boolean),
    })), rename), () => renamed.length || typeChanged.length ? t('cat.saved_rewritten') : t('cat.saved'))
    if (r.ok) rows = fromData()
    busy = false
  }
</script>

<div class="flex items-start justify-between">
  <div>
    <h2 class="text-[15px] font-semibold">{t('st.categories')}</h2>
    <p class="mt-0.5 text-[13px] text-muted">{t('cat.subtitle')}</p>
  </div>
  <button class="btn btn-small" onclick={add}><Plus size={14} /> {t('cat.new')}</button>
</div>

<div class="mt-4 flex flex-col gap-2">
  {#each rows as r, i (i)}
    <div class="flex items-center gap-2 rounded-xl border border-line p-2 {duplicates.has(r.name.trim().toLowerCase()) ? 'border-neg!' : ''}">
      <CategoryIcon name={r.name || '?'} color={r.type === INCOME ? 'var(--pos)' : categoryColor(colors, r.orig)} size={30} />
      <input class="field w-40! py-1.5" bind:value={r.name} placeholder={t('cat.name')} />
      <select class="field w-28! py-1.5 text-[13px]" bind:value={r.type}>
        <option value={EXPENSE}>{t('type.expense')}</option><option value={INCOME}>{t('type.income')}</option>
      </select>
      <input class="field flex-1 py-1.5 text-[13px]" bind:value={r.aliases} placeholder={t('cat.aliases')} />
      <label class="flex items-center gap-1.5 text-xs whitespace-nowrap text-fg-2" title={t('cat.no_charts_hint')}>
        <input type="checkbox" bind:checked={r.exclude} class="accent-[var(--accent)]" /> {t('cat.no_charts')}
      </label>
      <div class="flex">
        <button class="rounded p-1 text-muted hover:text-fg disabled:opacity-30" disabled={i === 0} onclick={() => move(i, -1)} aria-label={t('cat.up')}><ArrowUp size={14} /></button>
        <button class="rounded p-1 text-muted hover:text-fg disabled:opacity-30" disabled={i === rows.length - 1} onclick={() => move(i, 1)} aria-label={t('cat.down')}><ArrowDown size={14} /></button>
        <button class="rounded p-1 text-muted hover:text-neg" onclick={() => rows.splice(i, 1)} aria-label={t('common.delete')}><Trash2 size={14} /></button>
      </div>
    </div>
  {/each}
</div>

{#if renamed.length || typeChanged.length || removed.length}
  <div class="mt-4 flex gap-2.5 rounded-xl bg-warn-soft px-3.5 py-2.5 text-[13px] text-fg-2">
    <TriangleAlert size={17} class="mt-px shrink-0 text-warn" />
    <div>
      {#if renamed.length}<p>{t('cat.warn_renamed', renamed.map((r) => `${t('cat.quoted', r.orig)} → ${t('cat.quoted', r.name.trim())}`).join(', '))}</p>{/if}
      {#if typeChanged.length}<p>{t('cat.warn_type', quoted(typeChanged.map((r) => r.name)))}</p>{/if}
      {#if removed.length}<p>{t('cat.warn_removed', quoted(removed.map((c) => c.name)))}</p>{/if}
    </div>
  </div>
{/if}

<div class="mt-4 flex justify-end gap-2 border-t border-line pt-4">
  {#if changed}<button class="btn btn-text" onclick={() => (rows = fromData())}>{t('cat.undo')}</button>{/if}
  <button class="btn btn-primary" disabled={!valid || !changed || busy} onclick={save}>{t('cat.save')}</button>
</div>
