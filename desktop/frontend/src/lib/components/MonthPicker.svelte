<script lang="ts">
  import { ChevronLeft, ChevronRight } from '@lucide/svelte'
  import { monthKeys, ui } from '../state.svelte'
  import { capitalize, monthName } from '../format'
  import { t } from '../i18n.svelte'

  const keys = $derived(monthKeys())
  const i = $derived(keys.indexOf(ui.month))
  const [year, month] = $derived(ui.month.split('-').map(Number))

  const go = (delta: number) => {
    const j = i + delta
    if (j >= 0 && j < keys.length) ui.month = keys[j]
  }
</script>

<div class="flex items-center gap-1">
  <button
    class="grid size-8 place-items-center rounded-lg text-fg-2 transition hover:bg-surface-2 disabled:opacity-30"
    disabled={i <= 0} onclick={() => go(-1)} aria-label={t('month.prev')}
  ><ChevronLeft size={18} /></button>
  <h1 class="min-w-[11.5rem] text-center text-[22px] font-semibold tracking-tight">
    {month ? capitalize(monthName(month)) : ''} <span class="text-muted">{year}</span>
  </h1>
  <button
    class="grid size-8 place-items-center rounded-lg text-fg-2 transition hover:bg-surface-2 disabled:opacity-30"
    disabled={i >= keys.length - 1} onclick={() => go(1)} aria-label={t('month.next')}
  ><ChevronRight size={18} /></button>
</div>
