<script lang="ts">
  import type { EChartsOption } from 'echarts'
  import { ArrowDownRight, ArrowUpRight, ChartPie, ChevronRight, Ellipsis, FileSpreadsheet, FolderOpen, List, Plus, Receipt, Search, Send, X } from '@lucide/svelte'
  import { app, avvisa, esegui, tema, ui } from '../lib/stato.svelte'
  import { apriCartellaEstratti, apriExcel, applicaCostiFissi, inviaReport } from '../lib/api'
  import { coloreCategoria, coloriCategorie } from '../lib/categorie'
  import { ALTRO } from '../lib/tema'
  import { ESITO } from '../lib/esito'
  import { asseCategorie, asseEuro, opzioniTorta, riga, tooltipBase } from '../lib/grafici'
  import { euro, euroDiviso, giornoMeseBreve, MESI, percento } from '../lib/formato'
  import Grafico from '../lib/components/Grafico.svelte'
  import IconaCategoria from '../lib/components/IconaCategoria.svelte'
  import ListaMovimenti from '../lib/components/ListaMovimenti.svelte'
  import SelettoreMese from '../lib/components/SelettoreMese.svelte'

  const d = $derived(app.dati!)
  const m = $derived(d.mesi[ui.mese])
  const p = $derived(d.previsione)
  const colori = $derived(coloriCategorie(d.categorie))
  const esclusi = $derived(new Set(d.categorie.filter((c) => c.escludi_grafico).map((c) => c.nome)))
  const inCorso = $derived(ui.mese === d.oggi.slice(0, 7))

  const risparmio = $derived(m.guadagni - m.spese)
  const delta = $derived(m.confronto && m.confronto.spese ? (m.spese - m.confronto.spese) / m.confronto.spese : null)

  // ---- filtri incrociati: clic su una barra (giorno/settimana) o su una categoria
  let filtroGiorni = $state<{ da: number; a: number; nome: string } | null>(null)
  let filtroCat = $state<string | null>(null)
  $effect(() => { ui.mese; filtroGiorni = null; filtroCat = null })   // cambio mese: si riparte puliti
  const nelPeriodo = (iso: string) => !filtroGiorni ||
    (Number(iso.slice(8, 10)) >= filtroGiorni.da && Number(iso.slice(8, 10)) <= filtroGiorni.a)
  const scegliCat = (nome: string) => (filtroCat = filtroCat === nome ? null : nome)

  // ---- spese per categoria (senza le categorie escluse dai grafici)
  const perCategoria = $derived.by(() => {
    const tot = new Map<string, number>()
    for (const x of m.movimenti) if (x.tipo === 'Spesa' && !esclusi.has(x.categoria) && nelPeriodo(x.data))
      tot.set(x.categoria, (tot.get(x.categoria) ?? 0) + x.importo)
    const somma = [...tot.values()].reduce((a, b) => a + b, 0)
    return [...tot.entries()].sort((a, b) => b[1] - a[1])
      .map(([nome, v]) => ({ nome, v, quota: somma ? v / somma : 0 }))
  })
  const maxCat = $derived(Math.max(1, ...perCategoria.map((c) => c.v)))
  let formaCat = $state<'lista' | 'torta'>('lista')
  const opzioniCat = $derived(opzioniTorta(tema(), perCategoria.map((c) => ({ ...c, colore: coloreCategoria(colori, c.nome) })), filtroCat))

  // ---- spese giorno per giorno / settimana per settimana, impilate per categoria
  let vista = $state<'giorni' | 'settimane'>('giorni')
  let conFissi = $state(false)

  const barre = $derived.by(() => {
    const [anno, mese] = ui.mese.split('-').map(Number)
    const nGiorni = new Date(anno, mese, 0).getDate()
    const giorni = Array.from({ length: nGiorni }, (_, i) => i + 1)
    // settimane lunedì-domenica dentro il mese
    const settimane: { da: number; a: number }[] = []
    for (const g of giorni) {
      const lun = new Date(anno, mese - 1, g).getDay() === 1
      if (g === 1 || lun) settimane.push({ da: g, a: g })
      else settimane[settimane.length - 1].a = g
    }
    const gruppi = vista === 'giorni' ? giorni.map((g) => ({ da: g, a: g })) : settimane
    const nomeMese = MESI[mese - 1].slice(0, 3)
    const etichette = gruppi.map((x) => vista === 'giorni' ? String(x.da)
      : x.da === x.a ? `${x.da} ${nomeMese}` : `${x.da}–${x.a} ${nomeMese}`)
    const categorie = [...colori.keys()]
    const valori = new Map<string, number[]>([...categorie, 'Altro'].map((c) => [c, gruppi.map(() => 0)]))
    for (const x of m.movimenti) {
      if (x.tipo !== 'Spesa' || esclusi.has(x.categoria) || (!conFissi && x.fonte === 'Costo fisso')) continue
      if (filtroCat && x.categoria !== filtroCat) continue
      const g = Number(x.data.slice(8, 10))
      const i = gruppi.findIndex((y) => g >= y.da && g <= y.a)
      const c = valori.has(x.categoria) ? x.categoria : 'Altro'
      valori.get(c)![i] += x.importo
    }
    const weekend = gruppi.map((x) => vista === 'giorni' && [0, 6].includes(new Date(anno, mese - 1, x.da).getDay()))
    return { etichette, valori, weekend, nomeMese, anno, mese, gruppi }
  })

  const opzioniBarre = $derived.by((): EChartsOption => {
    const t = tema()
    const serie = [...barre.valori.entries()].filter(([, v]) => v.some((x) => x > 0))
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 12, bottom: 0, containLabel: true },
      tooltip: {
        trigger: 'axis', axisPointer: { type: 'shadow', shadowStyle: { color: t.scuro ? 'rgba(255,255,255,.04)' : 'rgba(0,0,0,.035)' } },
        ...tooltipBase(t),
        formatter: (ps: any) => {
          const righe = (ps as any[]).filter((x) => x.value > 0).sort((a, b) => b.value - a.value)
          if (!righe.length) return ''
          const tot = righe.reduce((s, x) => s + x.value, 0)
          const titolo = vista === 'giorni' ? `${ps[0].axisValue} ${barre.nomeMese}` : ps[0].axisValue
          return `<div style="font-weight:600;margin-bottom:4px">${titolo} · ${euro(tot)}</div>` +
            righe.map((x) => riga(x.color, x.seriesName, euro(x.value))).join('') +
            `<div style="color:${t.muted};margin-top:6px;font-size:11px">clic per vedere i movimenti</div>`
        },
      },
      xAxis: asseCategorie(t, barre.etichette, { interval: vista === 'giorni' ? (i: number) => i === 0 || (i + 1) % 5 === 0 : 0 }),
      yAxis: asseEuro(t),
      series: serie.map(([nome, v], k) => ({
        name: nome, type: 'bar', stack: 'spese',
        data: v.map((y, i) => ({ value: y, itemStyle: filtroGiorni && barre.gruppi[i].da !== filtroGiorni.da ? { opacity: 0.3 } : undefined })),
        barMaxWidth: vista === 'giorni' ? 16 : 36,
        itemStyle: {
          color: nome === 'Altro' ? ALTRO : coloreCategoria(colori, nome),
          borderColor: t.surface, borderWidth: 1,
          borderRadius: k === serie.length - 1 ? [3, 3, 0, 0] : 0,
        },
        emphasis: { focus: 'series' },
      })),
    }
  })

  // ---- movimenti
  let cerca = $state('')
  let filtro = $state<'tutti' | 'Spesa' | 'Guadagno'>('tutti')
  const movimenti = $derived(m.movimenti.filter((x) =>
    (filtro === 'tutti' || x.tipo === filtro) && nelPeriodo(x.data) && (!filtroCat || x.categoria === filtroCat) &&
    (!cerca || `${x.note} ${x.categoria}`.toLowerCase().includes(cerca.toLowerCase()))))

  const giornoPeriodo = $derived(p.giorni_periodo - p.giorni_rimanenti + 1)

  function clicBarra(e: { dataIndex: number }) {
    const g = barre.gruppi[e.dataIndex]
    if (!g) return
    const nome = vista === 'giorni' ? `${g.da} ${barre.nomeMese}` : barre.etichette[e.dataIndex]
    filtroGiorni = filtroGiorni?.da === g.da && filtroGiorni?.a === g.a ? null : { ...g, nome }
  }
  const hero = $derived(euroDiviso(p.al_giorno))

  // ---- menu ⋯
  let menu = $state(false)
  async function voce(f: () => Promise<unknown>) {
    menu = false
    try { await f() } catch (e) { avvisa((e as Error).message, 'errore') }
  }
  const fissi = () => { menu = false; esegui(() => applicaCostiFissi(ui.mese), (n) => n ? `${n} costi fissi registrati` : 'I costi fissi del mese sono già tutti registrati') }
  const report = () => voce(async () => { await inviaReport(ui.mese); avvisa('Report inviato in chat') })
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-center justify-between">
    <SelettoreMese />
    <div class="flex items-center gap-2">
      <button class="flex items-center gap-2 rounded-xl border border-line bg-surface px-3.5 py-2 text-sm font-medium shadow-card transition hover:bg-surface-2"
        onclick={() => (ui.dialogo = { tipo: 'movimento', mese: ui.mese })}>
        <Plus size={16} /> Aggiungi movimento
      </button>
      <div class="relative">
        <button class="rounded-xl border border-line bg-surface p-2 shadow-card transition hover:bg-surface-2" aria-label="Altre azioni"
          onclick={() => (menu = !menu)}><Ellipsis size={18} /></button>
        {#if menu}
          <button class="fixed inset-0 z-10 cursor-default" aria-label="Chiudi menu" onclick={() => (menu = false)}></button>
          <div class="absolute right-0 z-20 mt-1.5 w-64 rounded-xl border border-line bg-surface p-1 text-sm shadow-xl" style="animation: entra .12s ease-out">
            <button class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-left hover:bg-surface-2" onclick={fissi}><Receipt size={16} class="text-muted" /> Registra i costi fissi del mese</button>
            <button class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-left hover:bg-surface-2" onclick={report}><Send size={16} class="text-muted" /> Invia il report del mese in chat</button>
            <div class="my-1 border-t border-line"></div>
            <button class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-left hover:bg-surface-2" onclick={() => voce(() => apriExcel(ui.mese))}><FileSpreadsheet size={16} class="text-muted" /> Apri l’estratto in Excel</button>
            <button class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-left hover:bg-surface-2" onclick={() => voce(apriCartellaEstratti)}><FolderOpen size={16} class="text-muted" /> Apri la cartella degli estratti</button>
          </div>
        {/if}
      </div>
    </div>
  </header>

  <!-- riga 1: previsione + numeri del mese -->
  <section class="grid grid-cols-12 gap-4">
    <button
      class="col-span-5 flex flex-col rounded-2xl border border-line bg-surface p-5 text-left shadow-card transition hover:border-line-strong"
      onclick={() => (ui.pagina = 'previsione')}
    >
      <div class="flex items-center justify-between">
        <span class="text-sm text-fg-2">Oggi puoi spendere</span>
        <span class="rounded-full px-2.5 py-0.5 text-xs font-medium {ESITO[p.esito].cls}">{ESITO[p.esito].testo}</span>
      </div>
      <div class="mt-2 flex items-baseline gap-1">
        <span class="num text-[44px] leading-none font-semibold tracking-tight">{hero.intero}</span>
        <span class="num text-2xl font-semibold text-fg-2">,{hero.decimali} €</span>
        <span class="ml-1 text-sm text-muted">al giorno</span>
      </div>
      <p class="mt-3 text-[13px] leading-relaxed text-fg-2">{p.frase_esito}</p>
      <div class="mt-auto pt-5">
        <div class="mb-1.5 flex justify-between text-xs text-muted">
          <span>Stipendio {giornoMeseBreve(p.inizio)}</span>
          <span>giorno {giornoPeriodo} di {p.giorni_periodo}</span>
          <span>{giornoMeseBreve(p.fine)}</span>
        </div>
        <div class="h-1.5 overflow-hidden rounded-full bg-surface-2">
          <div class="h-full rounded-full bg-accent" style="width:{(giornoPeriodo / p.giorni_periodo) * 100}%"></div>
        </div>
        <div class="mt-3 flex items-center gap-1 text-xs font-medium text-accent">Apri la previsione <ChevronRight size={14} /></div>
      </div>
    </button>

    <div class="col-span-7 grid grid-cols-2 gap-4">
      <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
        <div class="text-sm text-fg-2">Spese</div>
        <div class="num mt-1 text-[28px] font-semibold tracking-tight">{euro(m.spese)}</div>
        {#if m.confronto && delta !== null}
          <div class="mt-2 flex items-center gap-1 text-xs">
            <span class="flex items-center font-medium {delta > 0 ? 'text-neg' : 'text-pos'}">
              {#if delta > 0}<ArrowUpRight size={14} />{:else}<ArrowDownRight size={14} />{/if}{percento(Math.abs(delta))}
            </span>
            <span class="text-muted">rispetto a {m.confronto.etichetta}</span>
          </div>
        {/if}
      </div>
      <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
        <div class="text-sm text-fg-2">Entrate</div>
        <div class="num mt-1 text-[28px] font-semibold tracking-tight">{euro(m.guadagni)}</div>
        {#if m.confronto}
          <div class="mt-2 text-xs text-muted">{euro(m.confronto.guadagni)} a {m.confronto.etichetta}</div>
        {/if}
      </div>
      <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
        <div class="text-sm text-fg-2">{inCorso ? 'Risparmio finora' : 'Risparmio del mese'}</div>
        <div class="num mt-1 text-[28px] font-semibold tracking-tight {risparmio < 0 ? 'text-neg' : ''}">{euro(risparmio, true)}</div>
        <div class="mt-2 text-xs text-muted">entrate meno spese del mese</div>
      </div>
      <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
        <div class="text-sm text-fg-2">Saldo del conto</div>
        <div class="num mt-1 text-[28px] font-semibold tracking-tight">{euro(d.saldo_stimato_oggi)}</div>
        <div class="mt-2 text-xs text-muted">stimato dai movimenti registrati</div>
      </div>
    </div>
  </section>

  <!-- riga 2: grafici -->
  <section class="grid grid-cols-12 gap-4">
    <div class="col-span-8 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="mb-3 flex items-center justify-between">
        <div>
          <h2 class="text-[15px] font-semibold">Spese nel mese</h2>
          <p class="text-xs text-muted">{conFissi ? 'tutte le spese, costi fissi compresi' : 'spese variabili, senza i costi fissi'}</p>
        </div>
        <div class="flex items-center gap-3">
        <label class="flex cursor-pointer items-center gap-2 text-xs whitespace-nowrap text-fg-2">
          <input type="checkbox" bind:checked={conFissi} class="size-3.5 accent-[var(--accent)]" /> Costi fissi
        </label>
        <div class="flex rounded-lg bg-surface-2 p-0.5 text-xs font-medium">
          {#each ['giorni', 'settimane'] as v (v)}
            <button
              class="rounded-md px-3 py-1 transition {vista === v ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
              onclick={() => (vista = v as typeof vista)}
            >{v === 'giorni' ? 'Giorni' : 'Settimane'}</button>
          {/each}
        </div>
        </div>
      </div>
      <Grafico opzioni={opzioniBarre} altezza={250} onclick={clicBarra} />
    </div>

    <div class="col-span-4 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="flex items-start justify-between">
        <div>
          <h2 class="text-[15px] font-semibold">Dove vanno i soldi</h2>
          <p class="mb-4 text-xs text-muted">{filtroGiorni ? filtroGiorni.nome : 'tutto il mese'} · clic per filtrare</p>
        </div>
        <div class="flex rounded-lg bg-surface-2 p-0.5">
          <button class="rounded-md p-1.5 transition {formaCat === 'lista' ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (formaCat = 'lista')} aria-label="Lista"><List size={14} /></button>
          <button class="rounded-md p-1.5 transition {formaCat === 'torta' ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (formaCat = 'torta')} aria-label="Torta"><ChartPie size={14} /></button>
        </div>
      </div>
      {#if perCategoria.length === 0}
        <p class="py-8 text-center text-sm text-muted">Nessuna spesa {filtroGiorni ? 'in questo periodo' : 'in questo mese'}</p>
      {:else if formaCat === 'torta'}
        <Grafico opzioni={opzioniCat} altezza={220} onclick={(e) => e.name && scegliCat(e.name)} />
        <div class="mt-3 flex flex-wrap gap-x-3 gap-y-1.5">
          {#each perCategoria as c (c.nome)}
            <button class="flex items-center gap-1.5 text-xs transition {filtroCat && filtroCat !== c.nome ? 'opacity-40' : ''}"
              onclick={() => scegliCat(c.nome)}>
              <span class="size-2 rounded-sm" style="background:{coloreCategoria(colori, c.nome)}"></span>
              {c.nome} <span class="num text-muted">{percento(c.quota)}</span>
            </button>
          {/each}
        </div>
      {:else}
        <div class="-mx-2 flex flex-col gap-1">
          {#each perCategoria as c (c.nome)}
            {@const col = coloreCategoria(colori, c.nome)}
            <button
              class="flex items-center gap-3 rounded-xl px-2 py-1.5 text-left transition hover:bg-surface-2
                {filtroCat === c.nome ? 'bg-surface-2' : ''} {filtroCat && filtroCat !== c.nome ? 'opacity-45' : ''}"
              onclick={() => scegliCat(c.nome)}
            >
              <IconaCategoria nome={c.nome} colore={col} dim={32} />
              <div class="min-w-0 flex-1">
                <div class="flex items-baseline justify-between gap-2 text-sm">
                  <span class="truncate">{c.nome}</span>
                  <span class="num font-medium">{euro(c.v)}</span>
                </div>
                <div class="mt-1.5 flex items-center gap-2">
                  <div class="h-1.5 flex-1 overflow-hidden rounded-full bg-surface-2">
                    <div class="h-full rounded-full" style="width:{(c.v / maxCat) * 100}%;background:{col}"></div>
                  </div>
                  <span class="num w-8 text-right text-[11px] text-muted">{percento(c.quota)}</span>
                </div>
              </div>
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </section>

  <!-- riga 3: movimenti -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <div class="flex items-center justify-between gap-4">
      <div>
        <h2 class="text-[15px] font-semibold">Movimenti</h2>
        <p class="text-xs text-muted">{m.movimenti.length} nel mese</p>
      </div>
      <div class="flex items-center gap-2">
        <div class="flex rounded-lg bg-surface-2 p-0.5 text-xs font-medium">
          {#each [['tutti', 'Tutti'], ['Spesa', 'Spese'], ['Guadagno', 'Entrate']] as [v, nome] (v)}
            <button
              class="rounded-md px-3 py-1 transition {filtro === v ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
              onclick={() => (filtro = v as typeof filtro)}
            >{nome}</button>
          {/each}
        </div>
        <label class="flex items-center gap-2 rounded-lg border border-line px-2.5 py-1.5 text-sm focus-within:border-accent">
          <Search size={15} class="text-muted" />
          <input bind:value={cerca} placeholder="Cerca" class="w-40 bg-transparent outline-none placeholder:text-muted" />
        </label>
      </div>
    </div>
    {#if filtroGiorni || filtroCat}
      <div class="mt-3 flex flex-wrap items-center gap-2">
        {#if filtroGiorni}
          <button class="flex items-center gap-1.5 rounded-full bg-accent-soft py-1 pr-2 pl-3 text-xs font-medium text-accent" onclick={() => (filtroGiorni = null)}>
            {filtroGiorni.nome} <X size={13} />
          </button>
        {/if}
        {#if filtroCat}
          <button class="flex items-center gap-1.5 rounded-full bg-accent-soft py-1 pr-2 pl-3 text-xs font-medium text-accent" onclick={() => (filtroCat = null)}>
            {filtroCat} <X size={13} />
          </button>
        {/if}
        <span class="num text-xs text-muted">{movimenti.length} movimenti · {euro(movimenti.reduce((s, x) => s + (x.tipo === 'Spesa' ? -x.importo : x.importo), 0), true)}</span>
        <button class="text-xs text-muted underline-offset-2 hover:underline" onclick={() => { filtroGiorni = null; filtroCat = null }}>Togli filtri</button>
      </div>
    {/if}
    <div class="max-h-[560px] overflow-y-auto pr-1">
      <ListaMovimenti {movimenti} {colori} vuoto={cerca ? 'Nessun movimento trovato' : 'Nessun movimento in questo mese'}
        onscegli={(x) => (ui.dialogo = { tipo: 'movimento', mov: x, mese: ui.mese })} />
    </div>
  </section>
</div>
