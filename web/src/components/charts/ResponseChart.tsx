import { useMemo } from 'react'
import type { EChartsCoreOption } from 'echarts/core'
import { useEChart } from './useEChart'

/** Validated categorical palette (dark-surface steps), fixed slot order —
 * a variation keeps its color across every chart on the page. */
export const SERIES_COLORS = [
  '#3987e5', '#199e70', '#c98500', '#008300',
  '#9085e9', '#e66767', '#d55181', '#d95926',
] as const

const INK_2 = '#c3c2b7'
const MUTED = '#898781'
const GRIDLINE = '#2c2c2a'
const BASELINE = '#383835'
const SURFACE_RAISED = '#232322'

export interface ChartSeries {
  name: string
  color: string
  freqHz: number[]
  values: number[]
}

/** One log-frequency line chart. Editor pages pass a single series (no legend
 * box — the panel title names it); the compare page passes one per variation. */
export function ResponseChart({
  title, series, unit, height = 220, refLine, refLineLabel,
}: {
  title: string
  series: ChartSeries[]
  unit: string
  height?: number
  /** Optional horizontal reference (e.g. Xmax) drawn as a dashed line. */
  refLine?: number
  refLineLabel?: string
}) {
  const option = useMemo<EChartsCoreOption>(() => {
    const multi = series.length > 1
    return {
      animationDuration: 200,
      animationDurationUpdate: 200,
      grid: { left: 52, right: 16, top: multi ? 36 : 16, bottom: 28 },
      legend: multi
        ? {
            top: 4,
            left: 48,
            icon: 'roundRect',
            itemWidth: 12,
            itemHeight: 3,
            textStyle: { color: INK_2, fontSize: 11 },
          }
        : { show: false },
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'cross', label: { backgroundColor: SURFACE_RAISED, color: INK_2 } },
        backgroundColor: SURFACE_RAISED,
        borderColor: 'rgba(255,255,255,0.1)',
        textStyle: { color: INK_2, fontSize: 12 },
        valueFormatter: (v: unknown) => (typeof v === 'number' ? `${v.toFixed(2)} ${unit}` : '—'),
      },
      xAxis: {
        type: 'log',
        min: 'dataMin',
        max: 'dataMax',
        axisLine: { lineStyle: { color: BASELINE } },
        axisLabel: {
          color: MUTED,
          fontSize: 11,
          formatter: (v: number) => (v >= 1000 ? `${v / 1000}k` : String(v)),
        },
        splitLine: { show: true, lineStyle: { color: GRIDLINE } },
        minorSplitLine: { show: false },
      },
      yAxis: {
        type: 'value',
        scale: true,
        name: unit,
        nameTextStyle: { color: MUTED, fontSize: 11, align: 'right' },
        axisLabel: { color: MUTED, fontSize: 11 },
        splitLine: { lineStyle: { color: GRIDLINE } },
      },
      series: series.map((s) => ({
        name: s.name,
        type: 'line',
        showSymbol: false,
        smooth: false,
        lineStyle: { width: 2, color: s.color },
        itemStyle: { color: s.color },
        emphasis: { lineStyle: { width: 3 } },
        data: s.freqHz.map((f, i) => [f, s.values[i]]),
        ...(refLine !== undefined && s === series[0]
          ? {
              markLine: {
                silent: true,
                symbol: 'none',
                lineStyle: { color: '#ec835a', type: 'dashed', width: 1 },
                label: {
                  formatter: refLineLabel ?? '',
                  position: 'insideEndTop',
                  color: '#ec835a',
                  fontSize: 10,
                },
                data: [{ yAxis: refLine }],
              },
            }
          : {}),
      })),
    }
  }, [series, unit, refLine, refLineLabel])

  const ref = useEChart(option)

  return (
    <section className="card p-3">
      <h3 className="mb-1 px-1 text-xs font-medium uppercase tracking-wide text-muted">{title}</h3>
      <div ref={ref} style={{ height }} />
    </section>
  )
}
