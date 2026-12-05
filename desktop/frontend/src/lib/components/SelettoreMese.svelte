<script lang="ts">
  import { ChevronLeft, ChevronRight } from '@lucide/svelte'
  import { chiaviMesi, ui } from '../stato.svelte'
  import { MESI, maiuscola } from '../formato'

  const chiavi = $derived(chiaviMesi())
  const i = $derived(chiavi.indexOf(ui.mese))
  const [anno, mese] = $derived(ui.mese.split('-').map(Number))

  const vai = (delta: number) => {
    const j = i + delta
    if (j >= 0 && j < chiavi.length) ui.mese = chiavi[j]
  }
</script>

<div class="flex items-center gap-1">
  <button
    class="grid size-8 place-items-center rounded-lg text-fg-2 transition hover:bg-surface-2 disabled:opacity-30"
    disabled={i <= 0} onclick={() => vai(-1)} aria-label="Mese precedente"
  ><ChevronLeft size={18} /></button>
  <h1 class="min-w-[11.5rem] text-center text-[22px] font-semibold tracking-tight">
    {maiuscola(MESI[mese - 1] ?? '')} <span class="text-muted">{anno}</span>
  </h1>
  <button
    class="grid size-8 place-items-center rounded-lg text-fg-2 transition hover:bg-surface-2 disabled:opacity-30"
    disabled={i >= chiavi.length - 1} onclick={() => vai(1)} aria-label="Mese successivo"
  ><ChevronRight size={18} /></button>
</div>
