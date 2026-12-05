<script lang="ts">
  import type { EChartsOption } from 'echarts'
  import { Info, SlidersHorizontal } from '@lucide/svelte'
  import { app, tema } from '../lib/stato.svelte'
  import { coloreCategoria, coloriCategorie } from '../lib/categorie'
  import { ESITO } from '../lib/esito'
  import { euro, euro0, euroDiviso, giornoMese, giornoMeseBreve, data } from '../lib/formato'
  import Grafico from '../lib/components/Grafico.svelte'
  import IconaCategoria from '../lib/components/IconaCategoria.svelte'

  const d = $derived(app.dati!)
  const p = $derived(d.previsione)
  const colori = $derived(coloriCategorie(d.categorie))
  const hero = $derived(euroDiviso(p.al_giorno))
  const coloreEsito = $derived(tema()[ESITO[p.esito].colore])

  // percorso "se spendi quanto consigliato": la proiezione con al_giorno al posto del ritmo attuale
  const ideale = $derived(p.proiezione.map(([g, v], i) => [g, +(v + (p.media_giornaliera - p.al_giorno) * i).toFixed(2)]))

  const opzioni = $derived.by((): EChartsOption => {
    const t = tema()
    const tutti = [...p.serie, ...p.proiezione, ...ideale].map((x) => x[1] as number)
    const min = Math.min(0, p.target, ...tutti)
    const fineVis = new Date(data(p.fine).getTime() - 864e5).toISOString().slice(0, 10)
    const tooltipRiga = (col: string, nome: string, v: number) =>
      `<div style="display:flex;justify-content:space-between;gap:16px"><span><span style="display:inline-block;width:8px;height:8px;border-radius:4px;background:${col};margin-right:6px"></span>${nome}</span><span style="font-variant-numeric:tabular-nums">${euro(v)}</span></div>`
    return {
      animationDuration: 500,
      grid: { left: 4, right: 112, top: 20, bottom: 0, containLabel: true },
      tooltip: {
        trigger: 'axis', backgroundColor: t.surface, borderColor: t.line, padding: [8, 12],
        textStyle: { color: t.fg, fontSize: 12, fontFamily: 'Inter Variable' },
        extraCssText: 'box-shadow:0 6px 24px rgba(0,0,0,.12);border-radius:10px;',
        axisPointer: { type: 'line', lineStyle: { color: t.lineStrong } },
        formatter: (ps: any) => {
          const g = (ps as any[])[0]?.value?.[0]
          if (!g) return ''
          const righe = (ps as any[]).map((x) => tooltipRiga(x.color, x.seriesName, x.value[1]))
          return `<div style="font-weight:600;margin-bottom:4px">${giornoMese(g)}</div>${righe.join('')}`
        },
      },
      xAxis: {
        type: 'time', min: p.inizio, max: fineVis,
        axisLine: { lineStyle: { color: t.lineStrong } }, axisTick: { show: false }, splitLine: { show: false },
        axisLabel: { color: t.muted, fontSize: 11, formatter: (v: number) => giornoMeseBreve(new Date(v).toISOString()) , hideOverlap: true },
      },
      yAxis: {
        type: 'value', min: Math.floor(min / 100) * 100, splitNumber: 4,
        splitLine: { lineStyle: { color: t.line } },
        axisLabel: { color: t.muted, fontSize: 11, formatter: (v: number) => euro0(v) },
      },
      series: [
        {
          name: 'Saldo registrato', type: 'line', data: p.serie, showSymbol: false, smooth: 0.25,
          lineStyle: { width: 2.5, color: t.accent }, itemStyle: { color: t.accent },
          areaStyle: {
            color: { type: 'linear', x: 0, y: 0, x2: 0, y2: 1, colorStops: [
              { offset: 0, color: t.accent + '33' }, { offset: 1, color: t.accent + '00' }] },
          },
          markLine: {
            symbol: 'none', silent: true,
            label: { color: t.muted, fontSize: 11 },
            data: [
              { xAxis: p.aggiornato_al, lineStyle: { color: t.lineStrong, type: 'solid' }, label: { formatter: 'oggi', position: 'end' } },
              { yAxis: p.target, lineStyle: { color: t.fg2, type: [4, 4], width: 1 },
                label: { formatter: `Obiettivo ${euro0(p.target)}`, position: 'end', color: t.fg2, fontWeight: 500 } },
              ...(min < 0 ? [{ yAxis: 0, lineStyle: { color: t.neg, type: 'solid' as const, width: 1 }, label: { formatter: '0 €', position: 'end' as const, color: t.neg } }] : []),
            ],
          },
        },
        {
          name: 'A questo ritmo', type: 'line', data: p.proiezione, showSymbol: false,
          lineStyle: { width: 2.5, type: [6, 5], color: coloreEsito }, itemStyle: { color: coloreEsito },
          endLabel: { show: true, formatter: (x: any) => euro0(x.value[1]), color: coloreEsito, fontWeight: 600, fontSize: 12 },
        },
        {
          name: `Spendendo ${euro(p.al_giorno)} al giorno`, type: 'line', data: ideale, showSymbol: false,
          lineStyle: { width: 1.5, type: [2, 4], color: t.pos }, itemStyle: { color: t.pos },
        },
      ],
    }
  })

  const passi = $derived([
    { nome: 'Saldo di oggi', v: p.saldo_oggi, segno: '' },
    { nome: 'Costi fissi in arrivo', v: p.fissi_netto, segno: '−' },
    { nome: 'Obiettivo allo stipendio', v: p.target, segno: '−' },
    { nome: 'Puoi ancora spendere', v: p.disponibile, segno: '=' },
  ])
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-end justify-between">
    <div>
      <h1 class="text-[22px] font-semibold tracking-tight">Previsione</h1>
      <p class="text-sm text-muted">
        Da stipendio a stipendio: {giornoMese(p.inizio)} → {giornoMese(p.fine)}
        · stipendio il {p.giorno_stipendio}{p.giorno_auto ? ' (dall’ultimo registrato)' : ''}
      </p>
    </div>
    <button class="flex items-center gap-2 rounded-xl border border-line bg-surface px-3.5 py-2 text-sm font-medium shadow-card transition hover:bg-surface-2">
      <SlidersHorizontal size={16} /> Stipendio e obiettivo
    </button>
  </header>

  {#if p.dati_indietro > 0}
    <div class="flex items-center gap-2 rounded-xl border border-warn/30 bg-warn-soft px-4 py-2.5 text-sm text-warn">
      <Info size={16} /> I movimenti sono aggiornati al {giornoMese(p.aggiornato_al)}: esporta da Telegram per una previsione precisa.
    </div>
  {/if}

  <section class="grid grid-cols-12 gap-4">
    <div class="col-span-7 flex flex-col rounded-2xl border border-line bg-surface p-6 shadow-card">
      <div class="flex items-center justify-between">
        <span class="text-sm text-fg-2">Oggi puoi spendere</span>
        <span class="rounded-full px-2.5 py-0.5 text-xs font-medium {ESITO[p.esito].cls}">{ESITO[p.esito].testo}</span>
      </div>
      <div class="mt-2 flex items-baseline gap-1">
        <span class="num text-[64px] leading-none font-semibold tracking-tighter">{hero.intero}</span>
        <span class="num text-3xl font-semibold text-fg-2">,{hero.decimali} €</span>
        <span class="ml-2 text-base text-muted">al giorno</span>
      </div>
      <p class="mt-4 max-w-xl text-sm leading-relaxed text-fg-2">{p.frase_esito}</p>
      <p class="mt-auto pt-5 text-xs text-muted">
        Per mettere da parte {euro(p.obiettivo_risparmio)} entro il {giornoMese(p.fine)}.
        Solo per non andare in rosso: {euro(p.al_giorno_limite)} al giorno.
      </p>
    </div>

    <div class="col-span-5 flex flex-col divide-y divide-line rounded-2xl border border-line bg-surface shadow-card">
      <div class="p-5">
        <div class="text-sm text-fg-2">Ritmo attuale</div>
        <div class="mt-1 flex items-baseline gap-2">
          <span class="num text-2xl font-semibold">{euro(p.media_giornaliera)}</span><span class="text-sm text-muted">al giorno</span>
        </div>
        <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-surface-2">
          <div class="h-full rounded-full {p.media_giornaliera > p.al_giorno ? 'bg-neg' : 'bg-pos'}"
            style="width:{Math.min(100, (p.media_giornaliera / Math.max(p.al_giorno, p.media_giornaliera)) * 100)}%"></div>
        </div>
        <div class="mt-1.5 text-xs text-muted">
          spese variabili degli ultimi {p.giorni_con_dati} giorni · {p.media_giornaliera <= p.al_giorno ? 'sotto' : 'sopra'} il consigliato
        </div>
      </div>
      <div class="p-5">
        <div class="text-sm text-fg-2">Allo stipendio, a questo ritmo</div>
        <div class="num mt-1 text-2xl font-semibold" style="color:{coloreEsito}">{euro(p.saldo_previsto)}</div>
        <div class="mt-1 text-xs text-muted">
          {#if p.risparmio_previsto !== null}il conto {p.risparmio_previsto >= 0 ? 'cresce' : 'cala'} di {euro(Math.abs(p.risparmio_previsto))}{/if}
        </div>
      </div>
      <div class="p-5">
        <div class="text-sm text-fg-2">Obiettivo allo stipendio</div>
        <div class="num mt-1 text-2xl font-semibold">{euro(p.target)}</div>
        <div class="mt-1 text-xs text-muted">
          {#if p.saldo_prima_stipendio !== null}{euro(p.saldo_prima_stipendio)} prima dell’ultimo stipendio + {euro(p.obiettivo_risparmio)}{/if}
        </div>
      </div>
    </div>
  </section>

  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <div class="mb-2 flex items-start justify-between">
      <div>
        <h2 class="text-[15px] font-semibold">Saldo fino al prossimo stipendio</h2>
        <p class="text-xs text-muted">registrato fino a oggi, poi previsto</p>
      </div>
      <div class="flex gap-4 text-xs text-fg-2">
        <span class="flex items-center gap-1.5"><span class="h-0.5 w-4 rounded bg-accent"></span>Registrato</span>
        <span class="flex items-center gap-1.5"><span class="h-0 w-4 border-t-2 border-dashed" style="border-color:{coloreEsito}"></span>A questo ritmo</span>
        <span class="flex items-center gap-1.5"><span class="h-0 w-4 border-t-2 border-dotted border-pos"></span>Spendendo {euro(p.al_giorno)} al giorno</span>
      </div>
    </div>
    <Grafico {opzioni} altezza={300} />
  </section>

  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <h2 class="text-[15px] font-semibold">Come è calcolato</h2>
    <div class="mt-4 flex items-stretch gap-2">
      {#each passi as x, i (x.nome)}
        {#if i > 0}<div class="grid w-6 place-items-center text-lg text-muted">{x.segno}</div>{/if}
        <div class="flex-1 rounded-xl px-4 py-3 {i === passi.length - 1 ? 'bg-accent-soft' : 'bg-surface-2'}">
          <div class="text-xs text-muted">{x.nome}</div>
          <div class="num mt-0.5 text-lg font-semibold {i === passi.length - 1 ? 'text-accent' : ''}">{euro(x.v)}</div>
        </div>
      {/each}
      <div class="grid w-6 place-items-center text-lg text-muted">÷</div>
      <div class="flex-1 rounded-xl bg-surface-2 px-4 py-3">
        <div class="text-xs text-muted">Giorni allo stipendio</div>
        <div class="num mt-0.5 text-lg font-semibold">{p.giorni_rimanenti}</div>
      </div>
    </div>
    <p class="mt-3 text-xs text-muted">
      Il ritmo attuale conta solo le spese variabili: esclusi costi fissi, categorie escluse dai grafici e spese singole da {euro(d.impostazioni.soglia_straordinaria)} in su.
    </p>
  </section>

  <section class="grid grid-cols-2 gap-4">
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">Costi fissi in arrivo</h2>
      <p class="mb-3 text-xs text-muted">prima del prossimo stipendio · {euro(p.fissi_netto)}</p>
      {#each p.fissi_futuri as m (m.rif)}
        <div class="flex items-center gap-3 py-2">
          <IconaCategoria nome={m.categoria} colore={coloreCategoria(colori, m.categoria)} dim={32} />
          <div class="flex-1"><div class="text-sm">{m.note || m.categoria}</div><div class="text-xs text-muted">{giornoMese(m.data)}</div></div>
          <span class="num text-sm font-medium">{euro(-m.importo)}</span>
        </div>
      {:else}
        <p class="py-6 text-center text-sm text-muted">Nessun costo fisso da pagare prima dello stipendio</p>
      {/each}
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">Spese straordinarie</h2>
      <p class="mb-3 text-xs text-muted">già nel saldo, ma escluse dal ritmo giornaliero</p>
      {#each p.straordinarie as m (m.rif)}
        <div class="flex items-center gap-3 py-2">
          <IconaCategoria nome={m.categoria} colore={coloreCategoria(colori, m.categoria)} dim={32} />
          <div class="flex-1"><div class="text-sm">{m.note || m.categoria}</div><div class="text-xs text-muted">{giornoMese(m.data)}</div></div>
          <span class="num text-sm font-medium">{euro(-m.importo)}</span>
        </div>
      {:else}
        <p class="py-6 text-center text-sm text-muted">Nessuna spesa straordinaria in questo periodo</p>
      {/each}
    </div>
  </section>
</div>
