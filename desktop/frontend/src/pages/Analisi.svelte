<script lang="ts">
  import type { EChartsOption } from 'echarts'
  import { ChartColumn, ChartPie, List, Percent, X } from '@lucide/svelte'
  import { app, tema } from '../lib/stato.svelte'
  import { coloreCategoria, coloriCategorie } from '../lib/categorie'
  import { ALTRO } from '../lib/tema'
  import { asseCategorie, asseEuro, opzioniTorta, riga, tooltipBase } from '../lib/grafici'
  import {
    chiaveMese, chiaveNota, giorniPeriodo, mesiTra, movimentiPeriodo, nomeBreve, perChiave, somma, speseFiltrate,
    type FiltroAnalisi,
  } from '../lib/analisi'
  import { euro, euro0, giornoMese, maiuscola, percento } from '../lib/formato'
  import Grafico from '../lib/components/Grafico.svelte'
  import IconaCategoria from '../lib/components/IconaCategoria.svelte'

  const d = $derived(app.dati!)
  const colori = $derived(coloriCategorie(d.categorie))
  const tutti = $derived(Object.keys(d.mesi).sort())
  const meseOggi = $derived(d.oggi.slice(0, 7))
  const catSpesa = $derived(d.categorie.filter((c) => c.tipo === 'Spesa').map((c) => c.nome))
  const colore = (nome: string) => colori.get(nome) ?? ALTRO

  // ---------------------------------------------------------------- filtri
  let da = $state('')
  let a = $state('')
  let scelte = $state<string[]>([])
  let conFissi = $state(true)
  let conEscluse = $state(false)
  $effect(() => { if (!da && tutti.length) { da = tutti[Math.max(0, tutti.length - 12)]; a = tutti[tutti.length - 1] } })

  const preset = (n: number | null) => {
    a = tutti[tutti.length - 1]
    da = n === null ? tutti[0] : tutti[Math.max(0, tutti.length - n)]
  }
  const presetAttivo = $derived(a === tutti[tutti.length - 1]
    ? (da === tutti[0] ? 'tutto' : String(tutti.length - tutti.indexOf(da))) : '')
  const toggleCat = (nome: string) => (scelte = scelte.includes(nome) ? scelte.filter((x) => x !== nome) : [...scelte, nome])

  const f = $derived<FiltroAnalisi>({ da, a, categorie: new Set(scelte), conFissi, conEscluse })
  const mesi = $derived(da ? mesiTra(d, da, a) : [])
  const mesiCompleti = $derived(mesi.filter((k) => k !== meseOggi))
  const movs = $derived(da ? movimentiPeriodo(d, f) : [])
  const spese = $derived(da ? speseFiltrate(d, f) : [])
  const entrate = $derived(movs.filter((m) => m.tipo === 'Guadagno'))

  // ---------------------------------------------------------------- numeri chiave
  const totSpese = $derived(somma(spese))
  const totEntrate = $derived(somma(entrate))
  const speseTutte = $derived(somma(movs.filter((m) => m.tipo === 'Spesa')))
  const risparmio = $derived(totEntrate - speseTutte)
  const giorni = $derived(da ? giorniPeriodo(da, a, d.oggi) : [])
  const mediaMese = $derived(mesiCompleti.length ? somma(spese.filter((m) => chiaveMese(m.data) !== meseOggi)) / mesiCompleti.length : 0)

  // ---------------------------------------------------------------- mese per mese
  const opzioniMesi = $derived.by((): EChartsOption => {
    const t = tema()
    const s = perChiave(spese, (m) => chiaveMese(m.data))
    const e = perChiave(entrate, (m) => chiaveMese(m.data))
    const tutteSpese = perChiave(movs.filter((m) => m.tipo === 'Spesa'), (m) => chiaveMese(m.data))
    const ris = mesi.map((k) => +((e.get(k) ?? 0) - (tutteSpese.get(k) ?? 0)).toFixed(2))
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 28, bottom: 0, containLabel: true },
      tooltip: {
        trigger: 'axis', axisPointer: { type: 'shadow', shadowStyle: { color: t.scuro ? 'rgba(255,255,255,.04)' : 'rgba(0,0,0,.035)' } }, ...tooltipBase(t),
        formatter: (ps: any) => `<div style="font-weight:600;margin-bottom:4px">${maiuscola(ps[0].axisValue)}${mesi[ps[0].dataIndex] === meseOggi ? ' (in corso)' : ''}</div>` +
          (ps as any[]).map((x) => riga(x.color, x.seriesName, euro(x.value, x.seriesName === 'Risparmio'))).join(''),
      },
      xAxis: asseCategorie(t, mesi.map(nomeBreve)),
      yAxis: asseEuro(t),
      series: [
        { name: 'Entrate', type: 'bar', data: mesi.map((k) => +(e.get(k) ?? 0).toFixed(2)), barMaxWidth: 18, barGap: '20%',
          itemStyle: { color: t.pos, borderRadius: [3, 3, 0, 0] } },
        { name: scelte.length ? 'Spese (filtrate)' : 'Spese', type: 'bar', data: mesi.map((k) => +(s.get(k) ?? 0).toFixed(2)), barMaxWidth: 18,
          itemStyle: { color: t.accent, borderRadius: [3, 3, 0, 0] },
          markLine: mediaMese ? { symbol: 'none', silent: true, data: [{ yAxis: +mediaMese.toFixed(2) }],
            lineStyle: { color: t.fg2, type: [4, 4] }, label: { formatter: `media ${euro0(mediaMese)}`, position: 'insideEndTop', color: t.fg2, fontSize: 11 } } : undefined },
        { name: 'Risparmio', type: 'line', data: ris, symbol: 'circle', symbolSize: 6, smooth: 0.2,
          lineStyle: { color: t.fg, width: 2 }, itemStyle: { color: t.fg } },
      ],
    }
  })

  // ---------------------------------------------------------------- categorie nel tempo
  let formaCat = $state<'valori' | 'percentuale'>('valori')
  let vistaTorta = $state(false)
  const perCategoria = $derived([...perChiave(spese, (m) => m.categoria).entries()].sort((x, y) => y[1] - x[1]))
  const categorieUsate = $derived(perCategoria.map(([c]) => c))

  const opzioniCatTempo = $derived.by((): EChartsOption => {
    const t = tema()
    const perMese = new Map(mesi.map((k) => [k, perChiave(spese.filter((m) => chiaveMese(m.data) === k), (m) => m.categoria)]))
    const totMese = new Map(mesi.map((k) => [k, [...perMese.get(k)!.values()].reduce((s, v) => s + v, 0)]))
    const pct = formaCat === 'percentuale'
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 12, bottom: 0, containLabel: true },
      tooltip: {
        trigger: 'axis', axisPointer: { type: 'shadow', shadowStyle: { color: t.scuro ? 'rgba(255,255,255,.04)' : 'rgba(0,0,0,.035)' } }, ...tooltipBase(t),
        formatter: (ps: any) => {
          const k = mesi[ps[0].dataIndex]
          const righe = (ps as any[]).filter((x) => x.value > 0).sort((p, q) => q.value - p.value)
          return `<div style="font-weight:600;margin-bottom:4px">${maiuscola(ps[0].axisValue)} · ${euro(totMese.get(k) ?? 0)}</div>` +
            righe.map((x) => riga(x.color, x.seriesName, pct ? percento(x.value / 100) : euro(x.value))).join('')
        },
      },
      xAxis: asseCategorie(t, mesi.map(nomeBreve)),
      yAxis: pct ? { type: 'value', max: 100, splitNumber: 4, splitLine: { lineStyle: { color: t.line } },
        axisLabel: { color: t.muted, fontSize: 11, formatter: '{value}%' } } : asseEuro(t),
      series: categorieUsate.slice().reverse().map((c, i, arr) => ({
        name: c, type: 'bar', stack: 'cat', barMaxWidth: 28,
        data: mesi.map((k) => {
          const v = perMese.get(k)!.get(c) ?? 0
          return +(pct ? (totMese.get(k) ? (v / totMese.get(k)!) * 100 : 0) : v).toFixed(2)
        }),
        itemStyle: { color: colore(c), borderColor: t.surface, borderWidth: 1, borderRadius: i === arr.length - 1 ? [3, 3, 0, 0] : 0 },
        emphasis: { focus: 'series' },
      })),
    }
  })
  const opzioniTortaPeriodo = $derived(opzioniTorta(tema(), perCategoria.map(([nome, v]) => ({ nome, v, colore: colore(nome) })),
    scelte.length === 1 ? scelte[0] : null))

  // ---------------------------------------------------------------- tabella categoria × mese
  const tabella = $derived.by(() => {
    const righe = categorieUsate.map((c) => {
      const valori = mesi.map((k) => somma(spese.filter((m) => m.categoria === c && chiaveMese(m.data) === k)))
      const completi = valori.filter((_, i) => mesi[i] !== meseOggi)
      const media = completi.length ? completi.reduce((s, v) => s + v, 0) / completi.length : 0
      const ultimo = completi[completi.length - 1] ?? 0
      return { c, valori, tot: valori.reduce((s, v) => s + v, 0), media, delta: media ? (ultimo - media) / media : 0 }
    })
    const max = Math.max(1, ...righe.flatMap((r) => r.valori))
    return { righe, max }
  })
  const scintilla = (valori: number[]) => {
    const max = Math.max(1, ...valori)
    return valori.map((v, i) => `${(i / Math.max(1, valori.length - 1)) * 56},${18 - (v / max) * 16}`).join(' ')
  }

  // ---------------------------------------------------------------- abitudini: giorno della settimana e ora
  const GIORNI_BREVI = ['Lun', 'Mar', 'Mer', 'Gio', 'Ven', 'Sab', 'Dom']
  const opzioniSettimana = $derived.by((): EChartsOption => {
    const t = tema()
    const conta = [0, 0, 0, 0, 0, 0, 0]
    for (const g of giorni) conta[(new Date(g + 'T12:00').getDay() + 6) % 7]++
    const tot = perChiave(spese.filter((m) => m.fonte !== 'Costo fisso'), (m) => (new Date(m.data).getDay() + 6) % 7)
    const medie = GIORNI_BREVI.map((_, i) => +((tot.get(i) ?? 0) / Math.max(1, conta[i])).toFixed(2))
    const max = Math.max(...medie)
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 22, bottom: 0, containLabel: true },
      tooltip: { trigger: 'axis', axisPointer: { type: 'none' }, ...tooltipBase(t),
        formatter: (ps: any) => `<b>${['Lunedì', 'Martedì', 'Mercoledì', 'Giovedì', 'Venerdì', 'Sabato', 'Domenica'][ps[0].dataIndex]}</b><br>in media ${euro(ps[0].value)} di spese variabili` },
      xAxis: asseCategorie(t, GIORNI_BREVI),
      yAxis: { ...asseEuro(t), show: false },
      series: [{ type: 'bar', data: medie.map((v) => ({ value: v, itemStyle: { color: v === max ? t.accent : t.lineStrong, borderRadius: [4, 4, 0, 0] } })),
        barMaxWidth: 34, label: { show: true, position: 'top', color: t.fg2, fontSize: 11, formatter: (p: any) => euro0(p.value) } }],
    }
  })

  const FASCE = [['Notte', 0, 6], ['Mattina', 6, 12], ['Pranzo', 12, 15], ['Pomeriggio', 15, 19], ['Sera', 19, 24]] as const
  const opzioniOre = $derived.by((): EChartsOption => {
    const t = tema()
    const variabili = spese.filter((m) => m.fonte !== 'Costo fisso')
    const valori = FASCE.map(([, h0, h1]) => +somma(variabili.filter((m) => { const h = Number(m.data.slice(11, 13)); return h >= h0 && h < h1 })).toFixed(2))
    const max = Math.max(...valori)
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 22, bottom: 0, containLabel: true },
      tooltip: { trigger: 'axis', axisPointer: { type: 'none' }, ...tooltipBase(t),
        formatter: (ps: any) => `<b>${FASCE[ps[0].dataIndex][0]}</b> (${FASCE[ps[0].dataIndex][1]}–${FASCE[ps[0].dataIndex][2]})<br>${euro(ps[0].value)} · ${percento(ps[0].value / Math.max(1, valori.reduce((s, v) => s + v, 0)))}` },
      xAxis: asseCategorie(t, FASCE.map((x) => x[0])),
      yAxis: { ...asseEuro(t), show: false },
      series: [{ type: 'bar', data: valori.map((v) => ({ value: v, itemStyle: { color: v === max ? t.accent : t.lineStrong, borderRadius: [4, 4, 0, 0] } })),
        barMaxWidth: 34, label: { show: true, position: 'top', color: t.fg2, fontSize: 11, formatter: (p: any) => euro0(p.value) } }],
    }
  })

  // ---------------------------------------------------------------- calendario
  const opzioniCalendario = $derived.by((): EChartsOption => {
    const t = tema()
    const perGiorno = perChiave(spese, (m) => m.data.slice(0, 10))
    const dati = giorni.map((g) => [g, +(perGiorno.get(g) ?? 0).toFixed(2)])
    const valori = dati.map((x) => x[1] as number).filter((v) => v > 0).sort((p, q) => p - q)
    const p90 = valori[Math.floor(valori.length * 0.9)] ?? 100
    return {
      tooltip: { ...tooltipBase(t), formatter: (p: any) => `<b>${maiuscola(giornoMese(p.value[0]))}</b><br>${p.value[1] ? euro(p.value[1]) : 'nessuna spesa'}` },
      visualMap: { show: false, min: 0, max: p90, inRange: { color: [t.scuro ? '#1f2a3a' : '#eaf1fc', t.accent] } },
      calendar: {
        range: [giorni[0], giorni[giorni.length - 1]], cellSize: ['auto', 15], top: 24, left: 30, right: 6, bottom: 4,
        orient: 'horizontal', splitLine: { show: false },
        itemStyle: { color: t.scuro ? '#202020' : '#f6f6f3', borderColor: t.surface, borderWidth: 3 },
        dayLabel: { firstDay: 1, nameMap: ['D', 'L', 'M', 'M', 'G', 'V', 'S'], color: t.muted, fontSize: 10 },
        monthLabel: { nameMap: ['gen', 'feb', 'mar', 'apr', 'mag', 'giu', 'lug', 'ago', 'set', 'ott', 'nov', 'dic'], color: t.muted, fontSize: 11 },
        yearLabel: { show: false },
      },
      series: [{ type: 'heatmap', coordinateSystem: 'calendar', data: dati,
        itemStyle: { borderRadius: 3 }, emphasis: { itemStyle: { borderColor: t.fg, borderWidth: 1 } } }],
    }
  })

  // ---------------------------------------------------------------- andamento dentro il mese (cumulato)
  const opzioniCumulato = $derived.by((): EChartsOption => {
    const t = tema()
    const curve = mesi.map((k) => {
      const [y, m] = k.split('-').map(Number)
      const n = new Date(y, m, 0).getDate()
      const per = perChiave(spese.filter((x) => chiaveMese(x.data) === k), (x) => Number(x.data.slice(8, 10)))
      const limite = k === meseOggi ? Number(d.oggi.slice(8, 10)) : n
      let s = 0
      return { k, punti: Array.from({ length: limite }, (_, i) => { s += per.get(i + 1) ?? 0; return [i + 1, +s.toFixed(2)] }) }
    })
    const completi = curve.filter((c) => c.k !== meseOggi)
    const media = Array.from({ length: 31 }, (_, i) => {
      const v = completi.map((c) => c.punti[Math.min(i, c.punti.length - 1)]?.[1] ?? 0)
      return [i + 1, v.length ? +(v.reduce((s, x) => s + x, 0) / v.length).toFixed(2) : 0]
    })
    const ultimo = curve[curve.length - 1]
    return {
      animationDuration: 450,
      grid: { left: 4, right: 70, top: 12, bottom: 0, containLabel: true },
      tooltip: { trigger: 'axis', ...tooltipBase(t),
        formatter: (ps: any) => `<div style="font-weight:600;margin-bottom:4px">Giorno ${ps[0].value[0]}</div>` +
          (ps as any[]).filter((x) => x.seriesName !== '').map((x) => riga(x.color, x.seriesName, euro(x.value[1]))).join('') },
      xAxis: { type: 'value', min: 1, max: 31, interval: 5, axisLine: { lineStyle: { color: t.lineStrong } },
        splitLine: { show: false }, axisTick: { show: false }, axisLabel: { color: t.muted, fontSize: 11 } },
      yAxis: asseEuro(t),
      series: [
        ...curve.slice(0, -1).map((c) => ({ name: '', type: 'line' as const, data: c.punti, showSymbol: false, silent: true,
          lineStyle: { color: t.lineStrong, width: 1 }, itemStyle: { color: t.lineStrong }, tooltip: { show: false } })),
        { name: 'Media dei mesi', type: 'line', data: media, showSymbol: false, lineStyle: { color: t.fg2, width: 1.5, type: [5, 4] }, itemStyle: { color: t.fg2 },
          endLabel: { show: true, formatter: 'media', color: t.fg2, fontSize: 11 } },
        ...(ultimo ? [{ name: maiuscola(nomeBreve(ultimo.k)), type: 'line' as const, data: ultimo.punti, showSymbol: false,
          lineStyle: { color: t.accent, width: 2.5 }, itemStyle: { color: t.accent },
          endLabel: { show: true, formatter: nomeBreve(ultimo.k), color: t.accent, fontSize: 11, fontWeight: 600 } }] : []),
      ],
    }
  })

  // ---------------------------------------------------------------- liste
  const piuGrandi = $derived([...spese].sort((x, y) => y.importo - x.importo).slice(0, 8))
  const posti = $derived.by(() => {
    const g = new Map<string, { nome: string; n: number; tot: number; categoria: string }>()
    for (const m of spese.filter((x) => x.fonte !== 'Costo fisso')) {
      const k = chiaveNota(m)
      const v = g.get(k) ?? { nome: maiuscola(m.note || m.categoria), n: 0, tot: 0, categoria: m.categoria }
      v.n++; v.tot += m.importo; g.set(k, v)
    }
    return [...g.values()].sort((x, y) => y.tot - x.tot).slice(0, 8)
  })
  const maxPosti = $derived(Math.max(1, ...posti.map((p) => p.tot)))
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-end justify-between gap-4">
    <div>
      <h1 class="text-[22px] font-semibold tracking-tight">Analisi</h1>
      <p class="text-sm text-muted">Costi e andamenti su più mesi</p>
    </div>
    <div class="flex items-center gap-2">
      <div class="flex rounded-lg bg-surface-2 p-0.5 text-xs font-medium">
        {#each [['3', '3 mesi'], ['6', '6 mesi'], ['12', '12 mesi'], ['tutto', 'Tutto']] as [v, nome] (v)}
          <button class="rounded-md px-3 py-1.5 transition {presetAttivo === v ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => preset(v === 'tutto' ? null : Number(v))}>{nome}</button>
        {/each}
      </div>
      <div class="flex items-center gap-1.5 rounded-lg border border-line bg-surface px-2 py-1 text-xs">
        <select bind:value={da} class="bg-transparent outline-none">
          {#each tutti.filter((k) => k <= a) as k (k)}<option value={k}>{nomeBreve(k)}</option>{/each}
        </select>
        <span class="text-muted">→</span>
        <select bind:value={a} class="bg-transparent outline-none">
          {#each tutti.filter((k) => k >= da) as k (k)}<option value={k}>{nomeBreve(k)}</option>{/each}
        </select>
      </div>
    </div>
  </header>

  <!-- filtri categorie -->
  <section class="flex flex-wrap items-center gap-1.5">
    <button class="rounded-full border px-3 py-1 text-xs font-medium transition
      {scelte.length === 0 ? 'border-fg bg-fg text-bg' : 'border-line bg-surface text-fg-2 hover:border-line-strong'}"
      onclick={() => (scelte = [])}>Tutte le categorie</button>
    {#each catSpesa as c (c)}
      {@const on = scelte.includes(c)}
      <button class="flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium transition
        {on ? 'border-transparent text-fg' : 'border-line bg-surface text-fg-2 hover:border-line-strong'}"
        style={on ? `background:color-mix(in srgb, ${colore(c)} 18%, transparent)` : ''}
        onclick={() => toggleCat(c)}>
        <span class="size-2 rounded-full" style="background:{colore(c)}"></span>{c}{#if on}<X size={12} />{/if}
      </button>
    {/each}
    <div class="ml-auto flex items-center gap-4 text-xs text-fg-2">
      <label class="flex cursor-pointer items-center gap-1.5"><input type="checkbox" bind:checked={conFissi} class="accent-[var(--accent)]" /> Costi fissi</label>
      <label class="flex cursor-pointer items-center gap-1.5"><input type="checkbox" bind:checked={conEscluse} class="accent-[var(--accent)]" /> Categorie escluse dai grafici</label>
    </div>
  </section>

  {#if da}
  <!-- numeri chiave -->
  <section class="grid grid-cols-5 gap-4">
    {#each [
      ['Spese nel periodo', euro(totSpese), scelte.length ? `${scelte.length} categorie selezionate` : `${spese.length} movimenti`],
      ['Entrate', euro(totEntrate), `${entrate.length} movimenti`],
      ['Risparmio', euro(risparmio, true), totEntrate ? `${percento(risparmio / totEntrate)} delle entrate` : ''],
      ['Spesa media al mese', euro(mediaMese), `su ${mesiCompleti.length} mesi completi`],
      ['Spesa media al giorno', euro(totSpese / Math.max(1, giorni.length)), `su ${giorni.length} giorni`],
    ] as [nome, v, nota], i (nome)}
      <div class="rounded-2xl border border-line bg-surface p-4 shadow-card">
        <div class="text-xs text-fg-2">{nome}</div>
        <div class="num mt-1 text-xl font-semibold tracking-tight {i === 2 && risparmio < 0 ? 'text-neg' : ''}">{v}</div>
        <div class="mt-1 text-[11px] text-muted">{nota}</div>
      </div>
    {/each}
  </section>

  <!-- mese per mese -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <div class="mb-1 flex items-start justify-between">
      <div>
        <h2 class="text-[15px] font-semibold">Mese per mese</h2>
        <p class="text-xs text-muted">entrate, spese e risparmio (entrate meno tutte le spese)</p>
      </div>
      <div class="flex gap-4 text-xs text-fg-2">
        <span class="flex items-center gap-1.5"><span class="size-2.5 rounded-sm bg-pos"></span>Entrate</span>
        <span class="flex items-center gap-1.5"><span class="size-2.5 rounded-sm bg-accent"></span>Spese{scelte.length ? ' (filtrate)' : ''}</span>
        <span class="flex items-center gap-1.5"><span class="h-0.5 w-4 rounded bg-fg"></span>Risparmio</span>
      </div>
    </div>
    <Grafico opzioni={opzioniMesi} altezza={270} />
  </section>

  <!-- categorie nel tempo + torta -->
  <section class="grid grid-cols-12 gap-4">
    <div class="col-span-8 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="mb-3 flex items-start justify-between">
        <div>
          <h2 class="text-[15px] font-semibold">Categorie nel tempo</h2>
          <p class="text-xs text-muted">{formaCat === 'valori' ? 'quanto spendi per categoria ogni mese' : 'quota di ogni categoria sul totale del mese'}</p>
        </div>
        <div class="flex rounded-lg bg-surface-2 p-0.5">
          <button class="rounded-md p-1.5 transition {formaCat === 'valori' ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (formaCat = 'valori')} aria-label="Valori"><ChartColumn size={14} /></button>
          <button class="rounded-md p-1.5 transition {formaCat === 'percentuale' ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (formaCat = 'percentuale')} aria-label="Percentuale"><Percent size={14} /></button>
        </div>
      </div>
      <Grafico opzioni={opzioniCatTempo} altezza={280} />
    </div>
    <div class="col-span-4 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="mb-3 flex items-start justify-between">
        <div>
          <h2 class="text-[15px] font-semibold">Ripartizione</h2>
          <p class="text-xs text-muted">tutto il periodo · clic per filtrare</p>
        </div>
        <div class="flex rounded-lg bg-surface-2 p-0.5">
          <button class="rounded-md p-1.5 transition {vistaTorta ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (vistaTorta = true)} aria-label="Torta"><ChartPie size={14} /></button>
          <button class="rounded-md p-1.5 transition {!vistaTorta ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (vistaTorta = false)} aria-label="Lista"><List size={14} /></button>
        </div>
      </div>
      {#if vistaTorta}
        <Grafico opzioni={opzioniTortaPeriodo} altezza={210} onclick={(e) => e.name && toggleCat(e.name)} />
      {/if}
      <div class="mt-3 flex flex-col gap-1.5">
        {#each perCategoria.slice(0, vistaTorta ? 6 : 12) as [c, v] (c)}
          <button class="flex items-center gap-2 rounded-lg px-1.5 py-1 text-left text-sm transition hover:bg-surface-2" onclick={() => toggleCat(c)}>
            <span class="size-2.5 rounded-sm" style="background:{colore(c)}"></span>
            <span class="flex-1 truncate">{c}</span>
            <span class="num text-xs text-muted">{percento(v / Math.max(1, totSpese))}</span>
            <span class="num w-20 text-right font-medium">{euro0(v)}</span>
          </button>
        {/each}
      </div>
    </div>
  </section>

  <!-- tabella -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <h2 class="text-[15px] font-semibold">Categorie × mesi</h2>
    <p class="mb-3 text-xs text-muted">più è intenso il colore, più hai speso · l’ultima colonna confronta l’ultimo mese completo con la media</p>
    <div class="overflow-x-auto">
      <table class="num w-full border-separate border-spacing-0 text-[11px]">
        <thead>
          <tr class="text-muted">
            <th class="sticky left-0 bg-surface py-2 pr-3 text-left font-medium">Categoria</th>
            {#each mesi as k (k)}<th class="px-0.5 py-2 text-right font-medium whitespace-nowrap">{nomeBreve(k)}</th>{/each}
            <th class="px-2 py-2 text-right font-medium">Totale</th>
            <th class="px-2 py-2 text-right font-medium">Media</th>
            <th class="px-2 py-2 text-left font-medium">Andamento</th>
            <th class="py-2 pl-2 text-right font-medium">vs media</th>
          </tr>
        </thead>
        <tbody>
          {#each tabella.righe as r (r.c)}
            <tr class="group cursor-pointer" onclick={() => toggleCat(r.c)}>
              <td class="sticky left-0 border-t border-line bg-surface py-1.5 pr-3 group-hover:bg-surface-2">
                <span class="flex items-center gap-2 font-medium whitespace-nowrap">
                  <span class="size-2 rounded-full" style="background:{colore(r.c)}"></span>{r.c}
                </span>
              </td>
              {#each r.valori as v, i (i)}
                <td class="border-t border-line px-0.5 py-1.5 text-right group-hover:bg-surface-2">
                  <span class="inline-block rounded px-1 py-0.5 whitespace-nowrap"
                    style="background:color-mix(in srgb, {colore(r.c)} {Math.round((v / tabella.max) * 55)}%, transparent)">{v ? euro0(v) : '–'}</span>
                </td>
              {/each}
              <td class="border-t border-line px-2 py-1.5 text-right font-semibold group-hover:bg-surface-2">{euro0(r.tot)}</td>
              <td class="border-t border-line px-2 py-1.5 text-right text-fg-2 group-hover:bg-surface-2">{euro0(r.media)}</td>
              <td class="border-t border-line px-2 py-1.5 group-hover:bg-surface-2">
                <svg width="56" height="20" class="overflow-visible"><polyline points={scintilla(r.valori)} fill="none" stroke={colore(r.c)} stroke-width="1.6" stroke-linejoin="round" /></svg>
              </td>
              <td class="border-t border-line py-1.5 pl-2 text-right font-medium group-hover:bg-surface-2 {r.delta > 0.1 ? 'text-neg' : r.delta < -0.1 ? 'text-pos' : 'text-muted'}">
                {r.delta > 0 ? '+' : r.delta < 0 ? '−' : ''}{percento(Math.abs(r.delta))}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </section>

  <!-- abitudini -->
  <section class="grid grid-cols-2 gap-4">
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">Giorno della settimana</h2>
      <p class="mb-2 text-xs text-muted">spesa variabile media per giorno</p>
      <Grafico opzioni={opzioniSettimana} altezza={190} />
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">Momento della giornata</h2>
      <p class="mb-2 text-xs text-muted">spese variabili per fascia oraria (ora del messaggio)</p>
      <Grafico opzioni={opzioniOre} altezza={190} />
    </div>
  </section>

  <!-- calendario -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <h2 class="text-[15px] font-semibold">Calendario</h2>
    <p class="text-xs text-muted">spesa giorno per giorno · passa sopra un giorno per l’importo</p>
    <Grafico opzioni={opzioniCalendario} altezza={160} />
  </section>

  <!-- dentro il mese -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <h2 class="text-[15px] font-semibold">Come spendi durante il mese</h2>
    <p class="mb-2 text-xs text-muted">spesa cumulata giorno per giorno: l’ultimo mese confrontato con la media e con gli altri mesi (in grigio)</p>
    <Grafico opzioni={opzioniCumulato} altezza={260} />
  </section>

  <!-- liste -->
  <section class="grid grid-cols-2 gap-4">
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">Spese più grandi</h2>
      <p class="mb-2 text-xs text-muted">singoli movimenti nel periodo</p>
      {#each piuGrandi as m (m.rif)}
        <div class="flex items-center gap-3 py-1.5">
          <IconaCategoria nome={m.categoria} colore={colore(m.categoria)} dim={30} />
          <div class="min-w-0 flex-1"><div class="truncate text-sm">{maiuscola(m.note || m.categoria)}</div>
            <div class="text-xs text-muted">{m.categoria} · {giornoMese(m.data)} {m.data.slice(0, 4)}</div></div>
          <span class="num text-sm font-medium">{euro(-m.importo)}</span>
        </div>
      {/each}
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">Dove spendi di più</h2>
      <p class="mb-2 text-xs text-muted">raggruppato per nota del movimento, senza costi fissi</p>
      {#each posti as p (p.nome)}
        <div class="flex items-center gap-3 py-1.5">
          <IconaCategoria nome={p.categoria} colore={colore(p.categoria)} dim={30} />
          <div class="min-w-0 flex-1">
            <div class="flex justify-between text-sm"><span class="truncate">{p.nome}</span><span class="num font-medium">{euro(p.tot)}</span></div>
            <div class="mt-1 flex items-center gap-2">
              <div class="h-1 flex-1 overflow-hidden rounded-full bg-surface-2"><div class="h-full rounded-full" style="width:{(p.tot / maxPosti) * 100}%;background:{colore(p.categoria)}"></div></div>
              <span class="num text-[11px] text-muted">{p.n} volte · {euro(p.tot / p.n)} in media</span>
            </div>
          </div>
        </div>
      {/each}
    </div>
  </section>
  {/if}
</div>
