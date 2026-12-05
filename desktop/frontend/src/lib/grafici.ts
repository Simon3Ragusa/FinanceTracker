// Stile comune dei grafici ECharts (assi, tooltip, torta).
import type { EChartsOption } from 'echarts'
import type { Tema } from './tema'
import { euro, euro0, percento } from './formato'

export function tooltipBase(t: Tema) {
  return {
    backgroundColor: t.surface, borderColor: t.line, padding: [8, 12] as [number, number],
    textStyle: { color: t.fg, fontSize: 12, fontFamily: 'Inter Variable' },
    extraCssText: 'box-shadow:0 6px 24px rgba(0,0,0,.12);border-radius:10px;',
  }
}

export const riga = (col: string, nome: string, v: string) =>
  `<div style="display:flex;gap:16px;align-items:center;justify-content:space-between;min-width:170px">` +
  `<span><span style="display:inline-block;width:8px;height:8px;border-radius:2px;background:${col};margin-right:6px"></span>${nome}</span>` +
  `<span style="font-variant-numeric:tabular-nums">${v}</span></div>`

export function asseCategorie(t: Tema, dati: string[], extra: Record<string, unknown> = {}) {
  return {
    type: 'category' as const, data: dati,
    axisLine: { lineStyle: { color: t.lineStrong } }, axisTick: { show: false },
    axisLabel: { color: t.muted, fontSize: 11, margin: 10, ...extra },
  }
}

export function asseEuro(t: Tema, extra: Record<string, unknown> = {}) {
  return {
    type: 'value' as const, splitNumber: 4,
    splitLine: { lineStyle: { color: t.line } },
    axisLabel: { color: t.muted, fontSize: 11, formatter: (v: number) => euro0(v) },
    ...extra,
  }
}

/** Torta ad anello: una fetta per voce; la selezionata resta piena, le altre si attenuano. */
export function opzioniTorta(t: Tema, voci: { nome: string; v: number; colore: string }[],
  selezionata: string | null = null): EChartsOption {
  const tot = voci.reduce((s, x) => s + x.v, 0)
  return {
    animationDuration: 450,
    tooltip: {
      trigger: 'item', ...tooltipBase(t),
      formatter: (p: any) => riga(p.color, p.name, `${euro(p.value)} · ${percento(p.value / tot)}`),
    },
    series: [{
      type: 'pie', radius: ['58%', '88%'], center: ['50%', '50%'], avoidLabelOverlap: true,
      itemStyle: { borderColor: t.surface, borderWidth: 2, borderRadius: 4 },
      label: {
        show: true, position: 'center', formatter: () => `{a|${euro0(tot)}}\n{b|in totale}`,
        rich: { a: { fontSize: 20, fontWeight: 600, color: t.fg, fontFamily: 'Inter Variable' },
          b: { fontSize: 11, color: t.muted, padding: [4, 0, 0, 0] } },
      },
      emphasis: { scale: true, scaleSize: 4, label: { show: true } },
      labelLine: { show: false },
      data: voci.map((x) => ({
        name: x.nome, value: +x.v.toFixed(2),
        itemStyle: { color: x.colore, opacity: selezionata && selezionata !== x.nome ? 0.25 : 1 },
      })),
    }],
  }
}
