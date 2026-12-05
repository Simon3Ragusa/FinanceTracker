<script lang="ts">
  import * as echarts from 'echarts/core'
  import { BarChart, HeatmapChart, LineChart, PieChart } from 'echarts/charts'
  import { CalendarComponent, GridComponent, MarkLineComponent, TooltipComponent, VisualMapComponent } from 'echarts/components'
  import { SVGRenderer } from 'echarts/renderers'
  import { LegacyGridContainLabel } from 'echarts/features'
  import type { EChartsOption } from 'echarts'

  echarts.use([BarChart, LineChart, PieChart, HeatmapChart, GridComponent, MarkLineComponent, TooltipComponent,
    CalendarComponent, VisualMapComponent, SVGRenderer, LegacyGridContainLabel])

  let { opzioni, altezza = 260, onclick }: {
    opzioni: EChartsOption
    altezza?: number
    onclick?: (p: { dataIndex: number; seriesName?: string; name?: string; data?: unknown }) => void
  } = $props()

  let el: HTMLDivElement
  let grafico = $state.raw<echarts.ECharts | null>(null)

  $effect(() => {
    const g = echarts.init(el, null, { renderer: 'svg' })
    grafico = g
    const ro = new ResizeObserver(() => g.resize())
    ro.observe(el)
    return () => { ro.disconnect(); g.dispose() }
  })

  $effect(() => {
    grafico?.setOption(opzioni, true)
  })

  $effect(() => {
    const g = grafico
    if (!g || !onclick) return
    const h = (p: any) => onclick(p)
    g.on('click', h)
    g.getZr().setCursorStyle?.('pointer')
    return () => g.off('click', h)
  })
</script>

<div bind:this={el} class="w-full" style="height: {altezza}px"></div>
