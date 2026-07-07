import { useEffect, useRef } from 'react'
import * as echarts from 'echarts/core'
import { LineChart } from 'echarts/charts'
import {
  GridComponent, LegendComponent, MarkLineComponent, TooltipComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import type { EChartsCoreOption } from 'echarts/core'

echarts.use([LineChart, GridComponent, TooltipComponent, LegendComponent, MarkLineComponent, CanvasRenderer])

/** Manages one ECharts instance: init, option updates, container resize. */
export function useEChart(option: EChartsCoreOption) {
  const ref = useRef<HTMLDivElement>(null)
  const chart = useRef<echarts.ECharts | null>(null)

  useEffect(() => {
    if (!ref.current) return
    chart.current = echarts.init(ref.current)
    const obs = new ResizeObserver(() => chart.current?.resize())
    obs.observe(ref.current)
    return () => {
      obs.disconnect()
      chart.current?.dispose()
      chart.current = null
    }
  }, [])

  useEffect(() => {
    // notMerge=false + replaceMerge lets series count shrink (compare page)
    // while keeping smooth transitions for value-only updates.
    chart.current?.setOption(option, { replaceMerge: ['series'] })
  }, [option])

  return ref
}
