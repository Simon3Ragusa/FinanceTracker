<script lang="ts">
  import type { EChartsOption } from 'echarts'
  import { ChartColumn, ChartPie, List, Percent, X } from '@lucide/svelte'
  import { app, theme } from '../lib/state.svelte'
  import { categoryColors } from '../lib/categories'
  import { OTHER } from '../lib/theme'
  import { categoryAxis, euroAxis, pieOptions, row, baseTooltip } from '../lib/charts'
  import {
    monthKey, noteKey, periodDays, monthsBetween, periodTransactions, shortName, byKey, sum, filteredExpenses,
    type AnalysisFilter,
  } from '../lib/analysis'
  import { euro, euro0, dayMonth, capitalize, percent, weekday, monthShort } from '../lib/format'
  import { t, tn } from '../lib/i18n.svelte'
  import { EXPENSE, INCOME, SOURCE_FIXED } from '../lib/types'
  import Chart from '../lib/components/Chart.svelte'
  import CategoryIcon from '../lib/components/CategoryIcon.svelte'

  const d = $derived(app.data!)
  const colors = $derived(categoryColors(d.categories))
  const all = $derived(Object.keys(d.months).sort())
  const thisMonth = $derived(d.today.slice(0, 7))
  const expenseCats = $derived(d.categories.filter((c) => c.type === EXPENSE).map((c) => c.name))
  const color = (name: string) => colors.get(name) ?? OTHER
  const shadow = (dark: boolean) => ({ type: 'shadow' as const, shadowStyle: { color: dark ? 'rgba(255,255,255,.04)' : 'rgba(0,0,0,.035)' } })

  // ---------------------------------------------------------------- filters
  let from = $state('')
  let to = $state('')
  let chosen = $state<string[]>([])
  let withFixed = $state(true)
  let withExcluded = $state(false)
  $effect(() => { if (!from && all.length) { from = all[Math.max(0, all.length - 12)]; to = all[all.length - 1] } })

  const preset = (n: number | null) => {
    to = all[all.length - 1]
    from = n === null ? all[0] : all[Math.max(0, all.length - n)]
  }
  const activePreset = $derived(to === all[all.length - 1]
    ? (from === all[0] ? 'all' : String(all.length - all.indexOf(from))) : '')
  const toggleCat = (name: string) => (chosen = chosen.includes(name) ? chosen.filter((x) => x !== name) : [...chosen, name])

  const f = $derived<AnalysisFilter>({ from, to, categories: new Set(chosen), withFixed, withExcluded })
  const months = $derived(from ? monthsBetween(d, from, to) : [])
  const fullMonths = $derived(months.filter((k) => k !== thisMonth))
  const txs = $derived(from ? periodTransactions(d, f) : [])
  const expenses = $derived(from ? filteredExpenses(d, f) : [])
  const incomes = $derived(txs.filter((m) => m.type === INCOME))

  // ---------------------------------------------------------------- key numbers
  const totExpenses = $derived(sum(expenses))
  const totIncome = $derived(sum(incomes))
  const allExpenses = $derived(sum(txs.filter((m) => m.type === EXPENSE)))
  const savings = $derived(totIncome - allExpenses)
  const days = $derived(from ? periodDays(from, to, d.today) : [])
  const monthlyAverage = $derived(fullMonths.length ? sum(expenses.filter((m) => monthKey(m.date) !== thisMonth)) / fullMonths.length : 0)

  // ---------------------------------------------------------------- month by month
  const monthsOptions = $derived.by((): EChartsOption => {
    const th = theme()
    const s = byKey(expenses, (m) => monthKey(m.date))
    const e = byKey(incomes, (m) => monthKey(m.date))
    const everyExpense = byKey(txs.filter((m) => m.type === EXPENSE), (m) => monthKey(m.date))
    const sav = months.map((k) => +((e.get(k) ?? 0) - (everyExpense.get(k) ?? 0)).toFixed(2))
    const savName = t('an.savings')
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 28, bottom: 0, containLabel: true },
      tooltip: {
        trigger: 'axis', axisPointer: shadow(th.dark), ...baseTooltip(th),
        formatter: (ps: any) => `<div style="font-weight:600;margin-bottom:4px">${capitalize(ps[0].axisValue)}${months[ps[0].dataIndex] === thisMonth ? ` (${t('an.in_progress')})` : ''}</div>` +
          (ps as any[]).map((x) => row(x.color, x.seriesName, euro(x.value, x.seriesName === savName))).join(''),
      },
      xAxis: categoryAxis(th, months.map(shortName)),
      yAxis: euroAxis(th),
      series: [
        { name: t('an.income'), type: 'bar', data: months.map((k) => +(e.get(k) ?? 0).toFixed(2)), barMaxWidth: 18, barGap: '20%',
          itemStyle: { color: th.pos, borderRadius: [3, 3, 0, 0] } },
        { name: chosen.length ? t('an.expenses_filtered') : t('an.expenses'), type: 'bar', data: months.map((k) => +(s.get(k) ?? 0).toFixed(2)), barMaxWidth: 18,
          itemStyle: { color: th.accent, borderRadius: [3, 3, 0, 0] },
          markLine: monthlyAverage ? { symbol: 'none', silent: true, data: [{ yAxis: +monthlyAverage.toFixed(2) }],
            lineStyle: { color: th.fg2, type: [4, 4] }, label: { formatter: t('an.average_of', euro0(monthlyAverage)), position: 'insideEndTop', color: th.fg2, fontSize: 11 } } : undefined },
        { name: savName, type: 'line', data: sav, symbol: 'circle', symbolSize: 6, smooth: 0.2,
          lineStyle: { color: th.fg, width: 2 }, itemStyle: { color: th.fg } },
      ],
    }
  })

  // ---------------------------------------------------------------- categories over time
  let catShape = $state<'values' | 'percent'>('values')
  let pieView = $state(false)
  const byCategory = $derived([...byKey(expenses, (m) => m.category).entries()].sort((x, y) => y[1] - x[1]))
  const usedCategories = $derived(byCategory.map(([c]) => c))

  const catTimeOptions = $derived.by((): EChartsOption => {
    const th = theme()
    const perMonth = new Map(months.map((k) => [k, byKey(expenses.filter((m) => monthKey(m.date) === k), (m) => m.category)]))
    const monthTot = new Map(months.map((k) => [k, [...perMonth.get(k)!.values()].reduce((s, v) => s + v, 0)]))
    const pct = catShape === 'percent'
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 12, bottom: 0, containLabel: true },
      tooltip: {
        trigger: 'axis', axisPointer: shadow(th.dark), ...baseTooltip(th),
        formatter: (ps: any) => {
          const k = months[ps[0].dataIndex]
          const rows = (ps as any[]).filter((x) => x.value > 0).sort((p, q) => q.value - p.value)
          return `<div style="font-weight:600;margin-bottom:4px">${capitalize(ps[0].axisValue)} · ${euro(monthTot.get(k) ?? 0)}</div>` +
            rows.map((x) => row(x.color, x.seriesName, pct ? percent(x.value / 100) : euro(x.value))).join('')
        },
      },
      xAxis: categoryAxis(th, months.map(shortName)),
      yAxis: pct ? { type: 'value', max: 100, splitNumber: 4, splitLine: { lineStyle: { color: th.line } },
        axisLabel: { color: th.muted, fontSize: 11, formatter: '{value}%' } } : euroAxis(th),
      series: usedCategories.slice().reverse().map((c, i, arr) => ({
        name: c, type: 'bar', stack: 'cat', barMaxWidth: 28,
        data: months.map((k) => {
          const v = perMonth.get(k)!.get(c) ?? 0
          return +(pct ? (monthTot.get(k) ? (v / monthTot.get(k)!) * 100 : 0) : v).toFixed(2)
        }),
        itemStyle: { color: color(c), borderColor: th.surface, borderWidth: 1, borderRadius: i === arr.length - 1 ? [3, 3, 0, 0] : 0 },
        emphasis: { focus: 'series' },
      })),
    }
  })
  const periodPieOptions = $derived(pieOptions(theme(), byCategory.map(([name, v]) => ({ name, v, color: color(name) })),
    chosen.length === 1 ? chosen[0] : null))

  // ---------------------------------------------------------------- category × month table
  const table = $derived.by(() => {
    const rows = usedCategories.map((c) => {
      const values = months.map((k) => sum(expenses.filter((m) => m.category === c && monthKey(m.date) === k)))
      const complete = values.filter((_, i) => months[i] !== thisMonth)
      const average = complete.length ? complete.reduce((s, v) => s + v, 0) / complete.length : 0
      const last = complete[complete.length - 1] ?? 0
      return { c, values, tot: values.reduce((s, v) => s + v, 0), average, delta: average ? (last - average) / average : 0 }
    })
    const max = Math.max(1, ...rows.flatMap((r) => r.values))
    return { rows, max }
  })
  const sparkline = (values: number[]) => {
    const max = Math.max(1, ...values)
    return values.map((v, i) => `${(i / Math.max(1, values.length - 1)) * 56},${18 - (v / max) * 16}`).join(' ')
  }

  // ---------------------------------------------------------------- habits: weekday and time of day
  const WEEK = [0, 1, 2, 3, 4, 5, 6]
  const weekOptions = $derived.by((): EChartsOption => {
    const th = theme()
    const count = [0, 0, 0, 0, 0, 0, 0]
    for (const g of days) count[(new Date(g + 'T12:00').getDay() + 6) % 7]++
    const tot = byKey(expenses.filter((m) => m.source !== SOURCE_FIXED), (m) => (new Date(m.date).getDay() + 6) % 7)
    const averages = WEEK.map((i) => +((tot.get(i) ?? 0) / Math.max(1, count[i])).toFixed(2))
    const max = Math.max(...averages)
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 22, bottom: 0, containLabel: true },
      tooltip: { trigger: 'axis', axisPointer: { type: 'none' }, ...baseTooltip(th),
        formatter: (ps: any) => `<b>${capitalize(weekday(ps[0].dataIndex))}</b><br>${t('an.weekday_tip', euro(ps[0].value))}` },
      xAxis: categoryAxis(th, WEEK.map((i) => capitalize(weekday(i, 'short')))),
      yAxis: { ...euroAxis(th), show: false },
      series: [{ type: 'bar', data: averages.map((v) => ({ value: v, itemStyle: { color: v === max ? th.accent : th.lineStrong, borderRadius: [4, 4, 0, 0] } })),
        barMaxWidth: 34, label: { show: true, position: 'top', color: th.fg2, fontSize: 11, formatter: (p: any) => euro0(p.value) } }],
    }
  })

  const BANDS = [['an.night', 0, 6], ['an.morning', 6, 12], ['an.lunch', 12, 15], ['an.afternoon', 15, 19], ['an.evening', 19, 24]] as const
  const hoursOptions = $derived.by((): EChartsOption => {
    const th = theme()
    const variable = expenses.filter((m) => m.source !== SOURCE_FIXED)
    const values = BANDS.map(([, h0, h1]) => +sum(variable.filter((m) => { const h = Number(m.date.slice(11, 13)); return h >= h0 && h < h1 })).toFixed(2))
    const max = Math.max(...values)
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 22, bottom: 0, containLabel: true },
      tooltip: { trigger: 'axis', axisPointer: { type: 'none' }, ...baseTooltip(th),
        formatter: (ps: any) => { const b = BANDS[ps[0].dataIndex]; return `<b>${t(b[0])}</b> (${b[1]}–${b[2]})<br>${euro(ps[0].value)} · ${percent(ps[0].value / Math.max(1, values.reduce((s, v) => s + v, 0)))}` } },
      xAxis: categoryAxis(th, BANDS.map((x) => t(x[0]))),
      yAxis: { ...euroAxis(th), show: false },
      series: [{ type: 'bar', data: values.map((v) => ({ value: v, itemStyle: { color: v === max ? th.accent : th.lineStrong, borderRadius: [4, 4, 0, 0] } })),
        barMaxWidth: 34, label: { show: true, position: 'top', color: th.fg2, fontSize: 11, formatter: (p: any) => euro0(p.value) } }],
    }
  })

  // ---------------------------------------------------------------- calendar
  const calendarOptions = $derived.by((): EChartsOption => {
    const th = theme()
    const perDay = byKey(expenses, (m) => m.date.slice(0, 10))
    const data = days.map((g) => [g, +(perDay.get(g) ?? 0).toFixed(2)])
    const values = data.map((x) => x[1] as number).filter((v) => v > 0).sort((p, q) => p - q)
    const p90 = values[Math.floor(values.length * 0.9)] ?? 100
    // ECharts wants the day names starting from Sunday
    const dayNames = WEEK.map((i) => weekday((i + 6) % 7, 'narrow'))
    return {
      tooltip: { ...baseTooltip(th), formatter: (p: any) => `<b>${capitalize(dayMonth(p.value[0]))}</b><br>${p.value[1] ? euro(p.value[1]) : t('an.no_expenses')}` },
      visualMap: { show: false, min: 0, max: p90, inRange: { color: [th.dark ? '#1f2a3a' : '#eaf1fc', th.accent] } },
      calendar: {
        range: [days[0], days[days.length - 1]], cellSize: ['auto', 15], top: 24, left: 30, right: 6, bottom: 4,
        orient: 'horizontal', splitLine: { show: false },
        itemStyle: { color: th.dark ? '#202020' : '#f6f6f3', borderColor: th.surface, borderWidth: 3 },
        dayLabel: { firstDay: 1, nameMap: dayNames, color: th.muted, fontSize: 10 },
        monthLabel: { nameMap: Array.from({ length: 12 }, (_, i) => monthShort(i + 1)), color: th.muted, fontSize: 11 },
        yearLabel: { show: false },
      },
      series: [{ type: 'heatmap', coordinateSystem: 'calendar', data,
        itemStyle: { borderRadius: 3 }, emphasis: { itemStyle: { borderColor: th.fg, borderWidth: 1 } } }],
    }
  })

  // ---------------------------------------------------------------- pace inside the month (cumulative)
  const cumulativeOptions = $derived.by((): EChartsOption => {
    const th = theme()
    const curves = months.map((k) => {
      const [y, m] = k.split('-').map(Number)
      const n = new Date(y, m, 0).getDate()
      const per = byKey(expenses.filter((x) => monthKey(x.date) === k), (x) => Number(x.date.slice(8, 10)))
      const limit = k === thisMonth ? Number(d.today.slice(8, 10)) : n
      let s = 0
      return { k, points: Array.from({ length: limit }, (_, i) => { s += per.get(i + 1) ?? 0; return [i + 1, +s.toFixed(2)] }) }
    })
    const complete = curves.filter((c) => c.k !== thisMonth)
    const average = Array.from({ length: 31 }, (_, i) => {
      const v = complete.map((c) => c.points[Math.min(i, c.points.length - 1)]?.[1] ?? 0)
      return [i + 1, v.length ? +(v.reduce((s, x) => s + x, 0) / v.length).toFixed(2) : 0]
    })
    const last = curves[curves.length - 1]
    return {
      animationDuration: 450,
      grid: { left: 4, right: 70, top: 12, bottom: 0, containLabel: true },
      tooltip: { trigger: 'axis', ...baseTooltip(th),
        formatter: (ps: any) => `<div style="font-weight:600;margin-bottom:4px">${t('an.day', ps[0].value[0])}</div>` +
          (ps as any[]).filter((x) => x.seriesName !== '').map((x) => row(x.color, x.seriesName, euro(x.value[1]))).join('') },
      xAxis: { type: 'value', min: 1, max: 31, interval: 5, axisLine: { lineStyle: { color: th.lineStrong } },
        splitLine: { show: false }, axisTick: { show: false }, axisLabel: { color: th.muted, fontSize: 11 } },
      yAxis: euroAxis(th),
      series: [
        ...curves.slice(0, -1).map((c) => ({ name: '', type: 'line' as const, data: c.points, showSymbol: false, silent: true,
          lineStyle: { color: th.lineStrong, width: 1 }, itemStyle: { color: th.lineStrong }, tooltip: { show: false } })),
        { name: t('an.months_average'), type: 'line', data: average, showSymbol: false, lineStyle: { color: th.fg2, width: 1.5, type: [5, 4] }, itemStyle: { color: th.fg2 },
          endLabel: { show: true, formatter: t('an.average'), color: th.fg2, fontSize: 11 } },
        ...(last ? [{ name: capitalize(shortName(last.k)), type: 'line' as const, data: last.points, showSymbol: false,
          lineStyle: { color: th.accent, width: 2.5 }, itemStyle: { color: th.accent },
          endLabel: { show: true, formatter: shortName(last.k), color: th.accent, fontSize: 11, fontWeight: 600 } }] : []),
      ],
    }
  })

  // ---------------------------------------------------------------- lists
  const biggest = $derived([...expenses].sort((x, y) => y.amount - x.amount).slice(0, 8))
  const places = $derived.by(() => {
    const g = new Map<string, { name: string; n: number; tot: number; category: string }>()
    for (const m of expenses.filter((x) => x.source !== SOURCE_FIXED)) {
      const k = noteKey(m)
      const v = g.get(k) ?? { name: capitalize(m.note || m.category), n: 0, tot: 0, category: m.category }
      v.n++; v.tot += m.amount; g.set(k, v)
    }
    return [...g.values()].sort((x, y) => y.tot - x.tot).slice(0, 8)
  })
  const maxPlaces = $derived(Math.max(1, ...places.map((p) => p.tot)))

  const cards = $derived([
    [t('an.period_expenses'), euro(totExpenses), chosen.length ? tn('an.selected', chosen.length) : tn('an.n_transactions', expenses.length)],
    [t('an.income'), euro(totIncome), tn('an.n_transactions', incomes.length)],
    [t('an.savings'), euro(savings, true), totIncome ? t('an.of_income', percent(savings / totIncome)) : ''],
    [t('an.monthly_average'), euro(monthlyAverage), tn('an.over_full_months', fullMonths.length)],
    [t('an.daily_average'), euro(totExpenses / Math.max(1, days.length)), tn('an.over_days', days.length)],
  ])
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-end justify-between gap-4">
    <div>
      <h1 class="text-[22px] font-semibold tracking-tight">{t('nav.analysis')}</h1>
      <p class="text-sm text-muted">{t('an.subtitle')}</p>
    </div>
    <div class="flex items-center gap-2">
      <div class="flex rounded-lg bg-surface-2 p-0.5 text-xs font-medium">
        {#each [['3', t('an.months_n', 3)], ['6', t('an.months_n', 6)], ['12', t('an.months_n', 12)], ['all', t('an.all')]] as [v, name] (v)}
          <button class="rounded-md px-3 py-1.5 transition {activePreset === v ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => preset(v === 'all' ? null : Number(v))}>{name}</button>
        {/each}
      </div>
      <div class="flex items-center gap-1.5 rounded-lg border border-line bg-surface px-2 py-1 text-xs">
        <select bind:value={from} class="bg-transparent outline-none">
          {#each all.filter((k) => k <= to) as k (k)}<option value={k}>{shortName(k)}</option>{/each}
        </select>
        <span class="text-muted">→</span>
        <select bind:value={to} class="bg-transparent outline-none">
          {#each all.filter((k) => k >= from) as k (k)}<option value={k}>{shortName(k)}</option>{/each}
        </select>
      </div>
    </div>
  </header>

  <!-- category filters -->
  <section class="flex flex-wrap items-center gap-1.5">
    <button class="rounded-full border px-3 py-1 text-xs font-medium transition
      {chosen.length === 0 ? 'border-fg bg-fg text-bg' : 'border-line bg-surface text-fg-2 hover:border-line-strong'}"
      onclick={() => (chosen = [])}>{t('an.all_categories')}</button>
    {#each expenseCats as c (c)}
      {@const on = chosen.includes(c)}
      <button class="flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium transition
        {on ? 'border-transparent text-fg' : 'border-line bg-surface text-fg-2 hover:border-line-strong'}"
        style={on ? `background:color-mix(in srgb, ${color(c)} 18%, transparent)` : ''}
        onclick={() => toggleCat(c)}>
        <span class="size-2 rounded-full" style="background:{color(c)}"></span>{c}{#if on}<X size={12} />{/if}
      </button>
    {/each}
    <div class="ml-auto flex items-center gap-4 text-xs text-fg-2">
      <label class="flex cursor-pointer items-center gap-1.5"><input type="checkbox" bind:checked={withFixed} class="accent-[var(--accent)]" /> {t('ov.fixed_costs')}</label>
      <label class="flex cursor-pointer items-center gap-1.5"><input type="checkbox" bind:checked={withExcluded} class="accent-[var(--accent)]" /> {t('an.excluded')}</label>
    </div>
  </section>

  {#if from}
  <!-- key numbers -->
  <section class="grid grid-cols-5 gap-4">
    {#each cards as [name, v, note], i (i)}
      <div class="rounded-2xl border border-line bg-surface p-4 shadow-card">
        <div class="text-xs text-fg-2">{name}</div>
        <div class="num mt-1 text-xl font-semibold tracking-tight {i === 2 && savings < 0 ? 'text-neg' : ''}">{v}</div>
        <div class="mt-1 text-[11px] text-muted">{note}</div>
      </div>
    {/each}
  </section>

  <!-- month by month -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <div class="mb-1 flex items-start justify-between">
      <div>
        <h2 class="text-[15px] font-semibold">{t('an.month_by_month')}</h2>
        <p class="text-xs text-muted">{t('an.month_by_month_hint')}</p>
      </div>
      <div class="flex gap-4 text-xs text-fg-2">
        <span class="flex items-center gap-1.5"><span class="size-2.5 rounded-sm bg-pos"></span>{t('an.income')}</span>
        <span class="flex items-center gap-1.5"><span class="size-2.5 rounded-sm bg-accent"></span>{chosen.length ? t('an.expenses_filtered') : t('an.expenses')}</span>
        <span class="flex items-center gap-1.5"><span class="h-0.5 w-4 rounded bg-fg"></span>{t('an.savings')}</span>
      </div>
    </div>
    <Chart options={monthsOptions} height={270} />
  </section>

  <!-- categories over time + pie -->
  <section class="grid grid-cols-12 gap-4">
    <div class="col-span-8 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="mb-3 flex items-start justify-between">
        <div>
          <h2 class="text-[15px] font-semibold">{t('an.cat_time')}</h2>
          <p class="text-xs text-muted">{catShape === 'values' ? t('an.cat_time_values') : t('an.cat_time_percent')}</p>
        </div>
        <div class="flex rounded-lg bg-surface-2 p-0.5">
          <button class="rounded-md p-1.5 transition {catShape === 'values' ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (catShape = 'values')} aria-label={t('an.values')}><ChartColumn size={14} /></button>
          <button class="rounded-md p-1.5 transition {catShape === 'percent' ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (catShape = 'percent')} aria-label={t('an.percent')}><Percent size={14} /></button>
        </div>
      </div>
      <Chart options={catTimeOptions} height={280} />
    </div>
    <div class="col-span-4 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="mb-3 flex items-start justify-between">
        <div>
          <h2 class="text-[15px] font-semibold">{t('an.breakdown')}</h2>
          <p class="text-xs text-muted">{t('an.breakdown_hint')}</p>
        </div>
        <div class="flex rounded-lg bg-surface-2 p-0.5">
          <button class="rounded-md p-1.5 transition {pieView ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (pieView = true)} aria-label={t('ov.pie')}><ChartPie size={14} /></button>
          <button class="rounded-md p-1.5 transition {!pieView ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (pieView = false)} aria-label={t('ov.list')}><List size={14} /></button>
        </div>
      </div>
      {#if pieView}
        <Chart options={periodPieOptions} height={210} onclick={(e) => e.name && toggleCat(e.name)} />
      {/if}
      <div class="mt-3 flex flex-col gap-1.5">
        {#each byCategory.slice(0, pieView ? 6 : 12) as [c, v] (c)}
          <button class="flex items-center gap-2 rounded-lg px-1.5 py-1 text-left text-sm transition hover:bg-surface-2" onclick={() => toggleCat(c)}>
            <span class="size-2.5 rounded-sm" style="background:{color(c)}"></span>
            <span class="flex-1 truncate">{c}</span>
            <span class="num text-xs text-muted">{percent(v / Math.max(1, totExpenses))}</span>
            <span class="num w-20 text-right font-medium">{euro0(v)}</span>
          </button>
        {/each}
      </div>
    </div>
  </section>

  <!-- table -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <h2 class="text-[15px] font-semibold">{t('an.table')}</h2>
    <p class="mb-3 text-xs text-muted">{t('an.table_hint')}</p>
    <div class="overflow-x-auto">
      <table class="num w-full border-separate border-spacing-0 text-[11px]">
        <thead>
          <tr class="text-muted">
            <th class="sticky left-0 bg-surface py-2 pr-3 text-left font-medium">{t('an.category')}</th>
            {#each months as k (k)}<th class="px-0.5 py-2 text-right font-medium whitespace-nowrap">{shortName(k)}</th>{/each}
            <th class="px-2 py-2 text-right font-medium">{t('an.total')}</th>
            <th class="px-2 py-2 text-right font-medium">{t('an.average_col')}</th>
            <th class="px-2 py-2 text-left font-medium">{t('an.trend')}</th>
            <th class="py-2 pl-2 text-right font-medium">{t('an.vs_average')}</th>
          </tr>
        </thead>
        <tbody>
          {#each table.rows as r (r.c)}
            <tr class="group cursor-pointer" onclick={() => toggleCat(r.c)}>
              <td class="sticky left-0 border-t border-line bg-surface py-1.5 pr-3 group-hover:bg-surface-2">
                <span class="flex items-center gap-2 font-medium whitespace-nowrap">
                  <span class="size-2 rounded-full" style="background:{color(r.c)}"></span>{r.c}
                </span>
              </td>
              {#each r.values as v, i (i)}
                <td class="border-t border-line px-0.5 py-1.5 text-right group-hover:bg-surface-2">
                  <span class="inline-block rounded px-1 py-0.5 whitespace-nowrap"
                    style="background:color-mix(in srgb, {color(r.c)} {Math.round((v / table.max) * 55)}%, transparent)">{v ? euro0(v) : '–'}</span>
                </td>
              {/each}
              <td class="border-t border-line px-2 py-1.5 text-right font-semibold group-hover:bg-surface-2">{euro0(r.tot)}</td>
              <td class="border-t border-line px-2 py-1.5 text-right text-fg-2 group-hover:bg-surface-2">{euro0(r.average)}</td>
              <td class="border-t border-line px-2 py-1.5 group-hover:bg-surface-2">
                <svg width="56" height="20" class="overflow-visible"><polyline points={sparkline(r.values)} fill="none" stroke={color(r.c)} stroke-width="1.6" stroke-linejoin="round" /></svg>
              </td>
              <td class="border-t border-line py-1.5 pl-2 text-right font-medium group-hover:bg-surface-2 {r.delta > 0.1 ? 'text-neg' : r.delta < -0.1 ? 'text-pos' : 'text-muted'}">
                {r.delta > 0 ? '+' : r.delta < 0 ? '−' : ''}{percent(Math.abs(r.delta))}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </section>

  <!-- habits -->
  <section class="grid grid-cols-2 gap-4">
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">{t('an.weekday')}</h2>
      <p class="mb-2 text-xs text-muted">{t('an.weekday_hint')}</p>
      <Chart options={weekOptions} height={190} />
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">{t('an.time_of_day')}</h2>
      <p class="mb-2 text-xs text-muted">{t('an.time_of_day_hint')}</p>
      <Chart options={hoursOptions} height={190} />
    </div>
  </section>

  <!-- calendar -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <h2 class="text-[15px] font-semibold">{t('an.calendar')}</h2>
    <p class="text-xs text-muted">{t('an.calendar_hint')}</p>
    <Chart options={calendarOptions} height={160} />
  </section>

  <!-- inside the month -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <h2 class="text-[15px] font-semibold">{t('an.during_month')}</h2>
    <p class="mb-2 text-xs text-muted">{t('an.during_month_hint')}</p>
    <Chart options={cumulativeOptions} height={260} />
  </section>

  <!-- lists -->
  <section class="grid grid-cols-2 gap-4">
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">{t('an.biggest')}</h2>
      <p class="mb-2 text-xs text-muted">{t('an.biggest_hint')}</p>
      {#each biggest as m (m.ref)}
        <div class="flex items-center gap-3 py-1.5">
          <CategoryIcon name={m.category} color={color(m.category)} size={30} />
          <div class="min-w-0 flex-1"><div class="truncate text-sm">{capitalize(m.note || m.category)}</div>
            <div class="text-xs text-muted">{m.category} · {dayMonth(m.date)} {m.date.slice(0, 4)}</div></div>
          <span class="num text-sm font-medium">{euro(-m.amount)}</span>
        </div>
      {/each}
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">{t('an.places')}</h2>
      <p class="mb-2 text-xs text-muted">{t('an.places_hint')}</p>
      {#each places as p (p.name)}
        <div class="flex items-center gap-3 py-1.5">
          <CategoryIcon name={p.category} color={color(p.category)} size={30} />
          <div class="min-w-0 flex-1">
            <div class="flex justify-between text-sm"><span class="truncate">{p.name}</span><span class="num font-medium">{euro(p.tot)}</span></div>
            <div class="mt-1 flex items-center gap-2">
              <div class="h-1 flex-1 overflow-hidden rounded-full bg-surface-2"><div class="h-full rounded-full" style="width:{(p.tot / maxPlaces) * 100}%;background:{color(p.category)}"></div></div>
              <span class="num text-[11px] text-muted">{tn('an.times', p.n, euro(p.tot / p.n))}</span>
            </div>
          </div>
        </div>
      {/each}
    </div>
  </section>
  {/if}
</div>
