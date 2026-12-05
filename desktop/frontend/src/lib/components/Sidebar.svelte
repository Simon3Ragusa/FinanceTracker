<script lang="ts">
  import { ArrowDownToLine, ChartNoAxesColumn, ChartSpline, Landmark, ListChecks, Moon, PiggyBank, Send, Settings, Sun, TrendingUp } from '@lucide/svelte'
  import { applicaTema, app, ui, type Pagina } from '../stato.svelte'
  import { euro, giornoMese } from '../formato'
  import icona from '../../assets/icona.png'

  const voci: { id: Pagina; nome: string; icona: typeof Send }[] = [
    { id: 'panoramica', nome: 'Panoramica', icona: ChartNoAxesColumn },
    { id: 'analisi', nome: 'Analisi', icona: ChartSpline },
    { id: 'previsione', nome: 'Previsione', icona: TrendingUp },
    { id: 'budget', nome: 'Budget', icona: PiggyBank },
    { id: 'revisione', nome: 'Revisione', icona: ListChecks },
  ]

  const d = $derived(app.dati)
  const daRevisionare = $derived(d?.revisione.pendenti.length ?? 0)
  const auto = $derived(app.automazioni)
</script>

<aside class="flex w-60 shrink-0 flex-col border-r border-line bg-surface px-3 py-4">
  <div class="flex items-center gap-2.5 px-2 pb-6">
    <img src={icona} alt="" class="size-8" />
    <div>
      <div class="text-[15px] font-semibold tracking-tight">FinanceTracker</div>
      {#if d}<div class="text-xs text-muted">aggiornato al {giornoMese(d.previsione.aggiornato_al)}</div>{/if}
    </div>
  </div>

  <button class="mb-5 flex items-center justify-center gap-2 rounded-xl bg-fg px-3 py-2.5 text-sm font-medium text-bg shadow-card transition hover:opacity-90"
    onclick={() => (ui.dialogo = { tipo: 'export' })}>
    <Send size={16} /> Esporta da Telegram
  </button>

  <nav class="flex flex-col gap-0.5">
    {#each voci as v (v.id)}
      {@const Icona = v.icona}
      <button
        class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition
          {ui.pagina === v.id ? 'bg-surface-2 font-medium text-fg' : 'text-fg-2 hover:bg-surface-2/60 hover:text-fg'}"
        onclick={() => (ui.pagina = v.id)}
      >
        <Icona size={18} strokeWidth={ui.pagina === v.id ? 2.2 : 1.8} />
        <span class="flex-1 text-left">{v.nome}</span>
        {#if v.id === 'revisione' && daRevisionare}
          <span class="num rounded-full bg-warn-soft px-2 py-px text-[11px] font-medium text-warn">{daRevisionare}</span>
        {/if}
      </button>
    {/each}
  </nav>

  <button class="mt-0.5 flex items-center gap-3 rounded-lg px-3 py-2 text-sm text-fg-2 transition hover:bg-surface-2/60 hover:text-fg"
    onclick={() => (ui.dialogo = { tipo: 'banca' })}>
    <Landmark size={18} strokeWidth={1.8} /> Confronta con la banca
  </button>

  <div class="mt-auto flex flex-col gap-0.5">
    {#if app.aggiornamento?.disponibile}
      <button class="mb-2 flex items-center gap-2.5 rounded-xl bg-accent-soft px-3 py-2.5 text-left text-xs text-accent transition hover:opacity-85"
        onclick={() => (ui.dialogo = { tipo: 'aggiornamento' })}>
        <ArrowDownToLine size={16} class="shrink-0" />
        <span><span class="block font-medium">Versione {app.aggiornamento.ultima} disponibile</span>Clicca per aggiornare</span>
      </button>
    {/if}
    {#if auto?.errore}
      <div class="mb-2 rounded-xl bg-neg-soft px-3 py-2 text-xs text-neg" title={auto.errore}>
        Messaggi in chat non inviati: {auto.errore.length > 70 ? auto.errore.slice(0, 70) + '…' : auto.errore}
      </div>
    {/if}
    {#if d}
      <div class="mb-3 rounded-xl border border-line px-3 py-2.5">
        <div class="text-xs text-muted">Saldo stimato</div>
        <div class="num text-base font-semibold">{euro(d.saldo_stimato_oggi)}</div>
      </div>
    {/if}
    <button
      class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition
        {ui.pagina === 'impostazioni' ? 'bg-surface-2 font-medium' : 'text-fg-2 hover:bg-surface-2/60 hover:text-fg'}"
      onclick={() => (ui.pagina = 'impostazioni')}
    ><Settings size={18} strokeWidth={1.8} /> Impostazioni</button>
    <button
      class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm text-fg-2 transition hover:bg-surface-2/60 hover:text-fg"
      onclick={() => { ui.scuro = !ui.scuro; applicaTema() }}
    >
      {#if ui.scuro}<Sun size={18} strokeWidth={1.8} /> Tema chiaro{:else}<Moon size={18} strokeWidth={1.8} /> Tema scuro{/if}
    </button>
  </div>
</aside>
