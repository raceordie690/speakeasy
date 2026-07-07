import { useMemo, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { useCompare, useCreateComparison, useFinalizeDesign } from '../api/hooks'
import type { CompareItem } from '../api/types'
import { ResponseChart, SERIES_COLORS, type ChartSeries } from '../components/charts/ResponseChart'
import { EmptyState, Spinner } from '../components/ui'

/** Column spec for the summary table. `best` picks the winner to highlight. */
const METRICS: {
  key: string
  label: string
  value: (it: CompareItem) => number | undefined
  format: (v: number) => string
  best?: 'min' | 'max'
}[] = [
  { key: 'box', label: 'Box', value: () => undefined, format: () => '' },
  { key: 'f3', label: 'F3', value: (it) => it.summary.f3_hz, format: (v) => `${v.toFixed(1)} Hz`, best: 'min' },
  { key: 'ripple', label: 'Ripple', value: (it) => it.summary.ripple_db, format: (v) => `${v.toFixed(2)} dB`, best: 'min' },
  { key: 'sens', label: 'Sensitivity', value: (it) => it.summary.ref_spl_db, format: (v) => `${v.toFixed(1)} dB`, best: 'max' },
  { key: 'maxspl', label: 'Max SPL (Xmax)', value: (it) => it.summary.max_spl_db_at_xmax, format: (v) => `${v.toFixed(1)} dB`, best: 'max' },
  { key: 'ventv', label: 'Peak vent vel.', value: (it) => it.summary.peak_port_velocity_ms ?? it.summary.peak_terminus_velocity_ms, format: (v) => `${v.toFixed(1)} m/s`, best: 'min' },
  { key: 'portlen', label: 'Port length', value: (it) => it.summary.port_length_mm, format: (v) => `${v.toFixed(0)} mm` },
]

function boxDescription(it: CompareItem): string {
  if (it.summary.tl_quarter_wave_hz !== undefined) {
    return `TL, ¼-wave ${it.summary.tl_quarter_wave_hz.toFixed(0)} Hz`
  }
  if (it.summary.fb_hz !== undefined) return `ported, Fb ${it.summary.fb_hz.toFixed(0)} Hz`
  const qtc = it.summary.qtc
  return qtc !== undefined ? `sealed, Qtc ${qtc.toFixed(2)}` : 'sealed'
}

export function ComparePage() {
  const { projectId = '' } = useParams()
  const [params] = useSearchParams()
  const ids = useMemo(() => (params.get('v') ?? '').split(',').filter(Boolean), [params])
  const { data, isLoading, error } = useCompare(ids)
  const createComparison = useCreateComparison(projectId)
  const finalize = useFinalizeDesign()
  const [saveName, setSaveName] = useState('')
  const [savedAs, setSavedAs] = useState<string | null>(null)
  const [finalized, setFinalized] = useState<string | null>(null)

  const items = data?.items ?? []
  const colorOf = (i: number) => SERIES_COLORS[i % SERIES_COLORS.length]

  const seriesFor = (pick: (it: CompareItem) => number[] | undefined): ChartSeries[] =>
    items.flatMap((it, i) => {
      const values = pick(it)
      return values ? [{ name: it.label, color: colorOf(i), freqHz: it.curves.freq_hz, values }] : []
    })

  // Winners per metric for best-value highlighting.
  const winners = useMemo(() => {
    const map = new Map<string, string>()
    for (const metric of METRICS) {
      if (!metric.best) continue
      let bestID: string | undefined
      let bestVal: number | undefined
      for (const it of items) {
        const v = metric.value(it)
        if (v === undefined) continue
        if (bestVal === undefined || (metric.best === 'min' ? v < bestVal : v > bestVal)) {
          bestVal = v
          bestID = it.variation_id
        }
      }
      if (bestID) map.set(metric.key, bestID)
    }
    return map
  }, [items])

  if (!ids.length) return <EmptyState title="Nothing to compare" hint="Select variations in a design first." />
  if (isLoading) return <div className="flex justify-center py-12"><Spinner /></div>
  if (error) return <EmptyState title="Comparison failed" hint={(error as Error).message} />

  return (
    <div>
      <nav className="mb-1 text-xs text-muted">
        <Link to="/" className="hover:text-ink-2">Projects</Link> /{' '}
        <Link to={`/projects/${projectId}`} className="hover:text-ink-2">Project</Link> /
      </nav>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-xl font-semibold tracking-tight">Compare {items.length} variations</h1>
        <form
          className="flex items-center gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            createComparison.mutate(
              { name: saveName, variation_ids: ids },
              { onSuccess: (c) => setSavedAs(c.name) },
            )
          }}
        >
          {savedAs ? (
            <span className="text-sm text-good">Saved as “{savedAs}”</span>
          ) : (
            <>
              <input
                className="input w-56" placeholder="Name this comparison…" required
                value={saveName} onChange={(e) => setSaveName(e.target.value)}
              />
              <button className="btn-ghost" type="submit" disabled={createComparison.isPending || ids.length < 2}>
                Save
              </button>
            </>
          )}
        </form>
      </div>

      {/* Summary table: variations as rows, one metric per column; winners get
          the good-delta treatment (dot + color), never color alone. */}
      <div className="card mb-4 overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-hairline text-left">
              <th className="px-4 py-2.5 text-xs font-medium uppercase tracking-wide text-muted">Variation</th>
              {METRICS.map((mt) => (
                <th key={mt.key} className="px-4 py-2.5 text-xs font-medium uppercase tracking-wide text-muted">
                  {mt.label}
                </th>
              ))}
              <th className="px-4 py-2.5" />
            </tr>
          </thead>
          <tbody>
            {items.map((it, i) => (
              <tr key={it.variation_id} className="border-b border-hairline last:border-0">
                <td className="px-4 py-2.5">
                  <span className="mr-2 inline-block h-3 w-3 rounded-sm align-[-1px]" style={{ background: colorOf(i) }} />
                  <span className="font-medium">{it.label}</span>
                </td>
                {METRICS.map((mt) => {
                  if (mt.key === 'box') {
                    return <td key={mt.key} className="px-4 py-2.5 text-ink-2">{boxDescription(it)}</td>
                  }
                  const v = mt.value(it)
                  const isBest = winners.get(mt.key) === it.variation_id && items.length > 1
                  return (
                    <td key={mt.key} className={`px-4 py-2.5 tabular-nums ${isBest ? 'font-semibold text-good' : 'text-ink-2'}`}>
                      {v === undefined ? '—' : mt.format(v)}
                      {isBest && <span className="ml-1 text-[10px] align-top" title="best value">●</span>}
                    </td>
                  )
                })}
                <td className="px-4 py-2.5 text-right">
                  {finalized === it.variation_id ? (
                    <span className="text-xs text-good">Marked final ✓</span>
                  ) : (
                    <button
                      className="text-xs text-accent hover:underline"
                      onClick={() =>
                        finalize.mutate(
                          { designId: it.design_id, variationId: it.variation_id },
                          { onSuccess: () => setFinalized(it.variation_id) },
                        )
                      }
                    >
                      Mark final
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="flex flex-col gap-4">
        <ResponseChart title="Frequency response (half-space, 1 m, 2.83 V)" unit="dB SPL" series={seriesFor((it) => it.curves.spl_db)} height={300} />
        <div className="grid gap-4 xl:grid-cols-2">
          <ResponseChart title="Electrical impedance" unit="Ω" series={seriesFor((it) => it.curves.impedance_ohm)} />
          <ResponseChart title="Cone excursion" unit="mm" series={seriesFor((it) => it.curves.excursion_mm)} />
          {seriesFor((it) => it.curves.port_velocity_ms).length > 0 && (
            <ResponseChart title="Port air velocity" unit="m/s" series={seriesFor((it) => it.curves.port_velocity_ms)} refLine={17} refLineLabel="chuffing risk" />
          )}
          <ResponseChart title="Group delay" unit="ms" series={seriesFor((it) => it.curves.group_delay_ms)} />
        </div>
      </div>
    </div>
  )
}
