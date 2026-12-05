<script lang="ts">
  import { Pencil } from '@lucide/svelte'
  import { app, ui } from '../lib/stato.svelte'
  import { coloreCategoria, coloriCategorie } from '../lib/categorie'
  import { euro, percento } from '../lib/formato'
  import IconaCategoria from '../lib/components/IconaCategoria.svelte'
  import SelettoreMese from '../lib/components/SelettoreMese.svelte'
  import type { VoceBudget } from '../lib/tipi'

  const d = $derived(app.dati!)
  const m = $derived(d.mesi[ui.mese])
  const colori = $derived(coloriCategorie(d.categorie))
  const soglia = $derived(d.budget.soglia_avviso / 100)
  const modifica = () => (ui.dialogo = { tipo: 'budget' })

  const totale = $derived(m.budget.find((v) => v.nome === 'Totale spese'))
  const voci = $derived(m.budget.filter((v) => v.nome !== 'Totale spese'))

  // per il mese in corso: a che punto del mese siamo e dove si arriva a questo ritmo
  const avanzamento = $derived.by(() => {
    const [anno, mese] = ui.mese.split('-').map(Number)
    const nGiorni = new Date(anno, mese, 0).getDate()
    if (ui.mese !== d.oggi.slice(0, 7)) return { quota: 1, giorno: nGiorni, nGiorni, inCorso: false }
    const giorno = Number(d.oggi.slice(8, 10))
    return { quota: giorno / nGiorni, giorno, nGiorni, inCorso: true }
  })

  const stato = (v: VoceBudget) => v.sforato ? 'neg' : v.perc >= soglia ? 'warn' : 'pos'
  const testoStato = (v: VoceBudget) => v.sforato ? `sforato di ${euro(-v.rimanente)}` : `restano ${euro(v.rimanente)}`
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-center justify-between">
    <SelettoreMese />
    <button class="flex items-center gap-2 rounded-xl border border-line bg-surface px-3.5 py-2 text-sm font-medium shadow-card transition hover:bg-surface-2" onclick={modifica}>
      <Pencil size={15} /> Modifica budget
    </button>
  </header>

  {#if m.budget.length === 0}
    <div class="rounded-2xl border border-dashed border-line-strong p-12 text-center">
      <p class="font-medium">Nessun budget impostato</p>
      <p class="mt-1 text-sm text-muted">Imposta un tetto di spesa mensile, totale o per categoria.</p>
      <button class="btn btn-primario mt-4" onclick={modifica}>Imposta il budget</button>
    </div>
  {:else}
    {#if totale}
      {@const s = stato(totale)}
      <section class="rounded-2xl border border-line bg-surface p-6 shadow-card">
        <div class="flex items-start justify-between">
          <div>
            <div class="text-sm text-fg-2">Budget del mese</div>
            <div class="mt-1 flex items-baseline gap-2">
              <span class="num text-[40px] leading-none font-semibold tracking-tight">{euro(totale.speso)}</span>
              <span class="num text-lg text-muted">di {euro(totale.budget)}</span>
            </div>
          </div>
          <div class="text-right">
            <div class="num text-2xl font-semibold text-{s}">{testoStato(totale)}</div>
            {#if avanzamento.inCorso}
              <div class="mt-1 text-xs text-muted">
                {euro(Math.max(0, totale.rimanente) / Math.max(1, avanzamento.nGiorni - avanzamento.giorno + 1))} al giorno fino a fine mese
              </div>
            {/if}
          </div>
        </div>
        <div class="relative mt-5 h-3 overflow-hidden rounded-full bg-surface-2">
          <div class="h-full rounded-full bg-{s}" style="width:{Math.min(100, totale.perc * 100)}%"></div>
        </div>
        {#if avanzamento.inCorso}
          <div class="relative mt-1 h-4 text-[11px] text-muted">
            <span class="absolute -translate-x-1/2" style="left:{avanzamento.quota * 100}%">▲ oggi</span>
          </div>
        {/if}
        <div class="mt-2 flex justify-between text-xs text-muted">
          <span>{percento(totale.perc)} usato</span>
          {#if totale.riporto}<span>include {euro(totale.riporto, true)} dai mesi precedenti</span>{/if}
        </div>
      </section>
    {/if}

    <section class="grid grid-cols-3 gap-4">
      {#each voci as v (v.nome)}
        {@const s = stato(v)}
        <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
          <div class="flex items-center gap-3">
            <IconaCategoria nome={v.nome} colore={coloreCategoria(colori, v.nome)} />
            <div class="flex-1">
              <div class="text-sm font-medium">{v.nome}</div>
              <div class="num text-xs text-muted">{euro(v.speso)} di {euro(v.budget)}</div>
            </div>
            <span class="num rounded-full px-2 py-0.5 text-xs font-medium bg-{s}-soft text-{s}">{percento(v.perc)}</span>
          </div>
          <div class="mt-4 h-2 overflow-hidden rounded-full bg-surface-2">
            <div class="h-full rounded-full bg-{s}" style="width:{Math.min(100, v.perc * 100)}%"></div>
          </div>
          <div class="mt-2 flex justify-between text-xs">
            <span class="num text-{s === 'pos' ? 'muted' : s}">{testoStato(v)}</span>
            {#if v.riporto}<span class="num text-muted">{euro(v.riporto, true)} riportati</span>{/if}
          </div>
        </div>
      {/each}
    </section>
    <p class="text-xs text-muted">
      Avviso in chat al {d.budget.soglia_avviso}% del budget{d.budget.riporta_avanzo ? ' · l’avanzo passa al mese successivo' : ''}.
    </p>
  {/if}
</div>
