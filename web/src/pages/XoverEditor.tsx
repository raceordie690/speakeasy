import { useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import {
  useDesigns, useDrivers, useMeasurements, useUpdateXover, useUploadMeasurement,
  useXover, useXoverGenerate, useXoverSimulate,
} from '../api/hooks'
import type {
  XoverConfig, XoverElement, XoverNetwork, XoverStage, XoverWay, XoverWaySource,
} from '../api/types'
import { ResponseChart, SERIES_COLORS, type ChartSeries } from '../components/charts/ResponseChart'
import { Field, NumberInput, Spinner } from '../components/ui'
import { useDebouncedValue } from '../hooks/useDebouncedValue'

const emptyWay = (n: number): XoverWay => ({
  name: `Way ${n}`,
  source: { type: 'design', design_id: '' },
  network: { stages: [] },
  inverted: false,
  level_db: 0,
})

const wayReady = (w: XoverWay) =>
  w.source.type === 'design' ? !!w.source.design_id : !!(w.source.frd_id && w.source.zma_id)

function elementValue(e: XoverElement): { value: number; unit: string; key: keyof XoverElement } {
  switch (e.kind) {
    case 'inductor':
      return { value: e.value_mh ?? 0, unit: 'mH', key: 'value_mh' }
    case 'capacitor':
      return { value: e.value_uf ?? 0, unit: 'µF', key: 'value_uf' }
    default:
      return { value: e.value_ohm ?? 0, unit: 'Ω', key: 'value_ohm' }
  }
}

/** Ladder stage list editor for one way's network. */
function NetworkEditor({ network, onChange }: { network: XoverNetwork; onChange: (n: XoverNetwork) => void }) {
  const patchStage = (i: number, s: XoverStage) => {
    const stages = network.stages.slice()
    stages[i] = s
    onChange({ stages })
  }
  return (
    <div className="flex flex-col gap-2">
      {network.stages.length === 0 && (
        <p className="text-xs text-muted">No filter — this way plays full range. Generate or add stages.</p>
      )}
      {network.stages.map((stage, i) => (
        <div key={i} className="rounded-lg border border-hairline p-2">
          <div className="mb-1.5 flex items-center justify-between">
            <button
              className={`rounded px-2 py-0.5 text-[11px] font-medium uppercase tracking-wide ${
                stage.shunt ? 'bg-raised text-ink-2' : 'bg-accent/20 text-accent'
              }`}
              title="Series stages sit in line with the driver; shunt stages go across to ground"
              onClick={() => patchStage(i, { ...stage, shunt: !stage.shunt })}
            >
              {stage.shunt ? 'Shunt' : 'Series'}
            </button>
            <button
              className="text-xs text-muted hover:text-critical"
              onClick={() => onChange({ stages: network.stages.filter((_, k) => k !== i) })}
            >
              Remove
            </button>
          </div>
          {stage.elements.map((el, j) => {
            const { value, unit, key } = elementValue(el)
            return (
              <div key={j} className="mb-1 flex items-center gap-2">
                <select
                  className="input w-28 py-1 text-xs"
                  value={el.kind}
                  onChange={(e) => {
                    const kind = e.target.value as XoverElement['kind']
                    const els = stage.elements.slice()
                    els[j] = kind === 'inductor' ? { kind, value_mh: 1 }
                      : kind === 'capacitor' ? { kind, value_uf: 10 } : { kind, value_ohm: 4 }
                    patchStage(i, { ...stage, elements: els })
                  }}
                >
                  <option value="inductor">Inductor</option>
                  <option value="capacitor">Capacitor</option>
                  <option value="resistor">Resistor</option>
                </select>
                <div className="flex-1">
                  <NumberInput
                    value={value} step={0.1} min={0.001} suffix={unit}
                    onChange={(v) => {
                      const els = stage.elements.slice()
                      els[j] = { kind: el.kind, [key]: v }
                      patchStage(i, { ...stage, elements: els })
                    }}
                  />
                </div>
                {stage.elements.length > 1 && (
                  <button
                    className="text-xs text-muted hover:text-critical"
                    onClick={() => patchStage(i, { ...stage, elements: stage.elements.filter((_, k) => k !== j) })}
                  >
                    ✕
                  </button>
                )}
              </div>
            )
          })}
          <button
            className="text-xs text-accent hover:underline"
            onClick={() => patchStage(i, { ...stage, elements: [...stage.elements, { kind: 'resistor', value_ohm: 4 }] })}
          >
            + component in branch
          </button>
        </div>
      ))}
      <button
        className="btn-ghost py-1.5 text-xs"
        onClick={() => onChange({ stages: [...network.stages, { shunt: false, elements: [{ kind: 'inductor', value_mh: 1 }] }] })}
      >
        Add stage
      </button>
    </div>
  )
}

/** Filter generator: alignment/order/fc/R → network via the API. */
function GeneratePanel({ onApply }: { onApply: (n: XoverNetwork) => void }) {
  const generate = useXoverGenerate()
  const [kind, setKind] = useState<'lowpass' | 'highpass'>('lowpass')
  const [alignment, setAlignment] = useState<'butterworth' | 'lr'>('lr')
  const [order, setOrder] = useState(4)
  const [fc, setFc] = useState(2000)
  const [r, setR] = useState(8)
  const [snap, setSnap] = useState(0)

  return (
    <div className="rounded-lg border border-hairline p-2">
      <div className="grid grid-cols-2 gap-2">
        <select className="input py-1 text-xs" value={kind} onChange={(e) => setKind(e.target.value as never)}>
          <option value="lowpass">Low-pass</option>
          <option value="highpass">High-pass</option>
        </select>
        <select
          className="input py-1 text-xs"
          value={`${alignment}${order}`}
          onChange={(e) => {
            const v = e.target.value
            const o = parseInt(v.slice(-1), 10)
            setAlignment(v.startsWith('lr') ? 'lr' : 'butterworth')
            setOrder(o)
          }}
        >
          <option value="lr4">LR4 (24 dB/oct)</option>
          <option value="lr2">LR2 (12 dB/oct)</option>
          <option value="butterworth1">BW1 (6 dB/oct)</option>
          <option value="butterworth2">BW2 (12 dB/oct)</option>
          <option value="butterworth3">BW3 (18 dB/oct)</option>
          <option value="butterworth4">BW4 (24 dB/oct)</option>
        </select>
        <NumberInput value={fc} step={50} min={100} suffix="Hz" onChange={setFc} />
        <NumberInput value={r} step={1} min={2} max={16} suffix="Ω" onChange={setR} />
      </div>
      <div className="mt-2 flex items-center gap-2">
        <select className="input flex-1 py-1 text-xs" value={snap} onChange={(e) => setSnap(Number(e.target.value))}>
          <option value={0}>Exact values</option>
          <option value={12}>Snap to E12</option>
          <option value={24}>Snap to E24</option>
        </select>
        <button
          className="btn-primary px-3 py-1.5 text-xs"
          disabled={generate.isPending}
          onClick={() =>
            generate.mutate(
              { kind, alignment, order, fc_hz: fc, r_ohm: r, snap_e: snap },
              { onSuccess: (res) => onApply(res.network) },
            )
          }
        >
          Generate
        </button>
      </div>
    </div>
  )
}

/** Upload FRD/ZMA measurements against a driver. */
function MeasurementUpload() {
  const { data: drivers } = useDrivers()
  const upload = useUploadMeasurement()
  const [driverId, setDriverId] = useState('')
  const [kind, setKind] = useState<'frd' | 'zma'>('frd')

  return (
    <div className="flex flex-wrap items-end gap-2">
      <div className="min-w-40 flex-1">
        <Field label="Driver">
          <select className="input py-1.5 text-xs" value={driverId} onChange={(e) => setDriverId(e.target.value)}>
            <option value="" disabled>Pick a driver…</option>
            {drivers?.map((d) => (
              <option key={d.id} value={d.id}>{d.manufacturer} {d.name}</option>
            ))}
          </select>
        </Field>
      </div>
      <Field label="Kind">
        <select className="input py-1.5 text-xs" value={kind} onChange={(e) => setKind(e.target.value as never)}>
          <option value="frd">FRD (response)</option>
          <option value="zma">ZMA (impedance)</option>
        </select>
      </Field>
      <Field label="File">
        <input
          className="input py-1 text-xs"
          type="file"
          accept=".frd,.zma,.txt"
          disabled={!driverId || upload.isPending}
          onChange={(e) => {
            const file = e.target.files?.[0]
            if (file) upload.mutate({ driverId, kind, file })
            e.target.value = ''
          }}
        />
      </Field>
      {upload.isPending && <Spinner />}
      {upload.error && <p className="text-xs text-critical">{(upload.error as Error).message}</p>}
    </div>
  )
}

export function XoverEditor() {
  const { projectId = '', xoverId = '' } = useParams()
  const { data: xo, isLoading } = useXover(xoverId)
  const { data: designs } = useDesigns(projectId)
  const { data: measurements } = useMeasurements()
  const update = useUpdateXover()

  const [name, setName] = useState('')
  const [ways, setWays] = useState<XoverWay[] | null>(null)
  const [dirty, setDirty] = useState(false)

  useEffect(() => {
    if (xo && ways === null) {
      setName(xo.name)
      setWays(xo.config.ways?.length ? xo.config.ways : [emptyWay(1), emptyWay(2)])
    }
  }, [xo, ways])

  const patchWay = (i: number, w: XoverWay) => {
    setWays((cur) => {
      const next = (cur ?? []).slice()
      next[i] = w
      return next
    })
    setDirty(true)
  }

  const readyWays = useMemo(
    () => (ways && ways.length > 0 && ways.every(wayReady) ? ways : null),
    [ways],
  )
  const debounced = useDebouncedValue(readyWays, 400)
  const { data: sim, error: simError, isFetching } = useXoverSimulate(debounced)

  if (isLoading || !xo || !ways) {
    return <div className="flex justify-center py-12"><Spinner /></div>
  }

  const colorOf = (i: number) => SERIES_COLORS[(i + 1) % SERIES_COLORS.length]
  const chartSeries: ChartSeries[] = sim
    ? [
        { name: 'Summed', color: SERIES_COLORS[0], freqHz: sim.freq_hz, values: sim.summed_db },
        ...sim.ways.map((w, i) => ({ name: w.name, color: colorOf(i), freqHz: sim.freq_hz, values: w.spl_db })),
      ]
    : []
  const nullSeries: ChartSeries[] = sim
    ? [
        { name: 'Summed', color: SERIES_COLORS[0], freqHz: sim.freq_hz, values: sim.summed_db },
        { name: 'Reverse null', color: SERIES_COLORS[5], freqHz: sim.freq_hz, values: sim.nulled_db },
      ]
    : []

  const frds = measurements?.filter((mm) => mm.kind === 'frd') ?? []
  const zmas = measurements?.filter((mm) => mm.kind === 'zma') ?? []

  return (
    <div>
      <nav className="mb-1 text-xs text-muted">
        <Link to="/" className="hover:text-ink-2">Projects</Link> /{' '}
        <Link to={`/projects/${projectId}`} className="hover:text-ink-2">Project</Link> /
      </nav>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <input
          className="max-w-xs bg-transparent text-xl font-semibold tracking-tight focus:outline-none"
          value={name}
          onChange={(e) => { setName(e.target.value); setDirty(true) }}
          aria-label="Crossover name"
        />
        <div className="flex items-center gap-2">
          {dirty && <span className="text-xs text-warning">Unsaved changes</span>}
          {isFetching && <Spinner />}
          <button
            className="btn-primary"
            disabled={!dirty || update.isPending}
            onClick={() =>
              update.mutate(
                { id: xo.id, name, config: { schema_version: 1, ways } satisfies XoverConfig },
                { onSuccess: () => setDirty(false) },
              )
            }
          >
            Save crossover
          </button>
        </div>
      </div>

      {sim && (
        <div className="mb-4 flex flex-wrap gap-2">
          <div className="card px-3 py-1.5">
            <span className="text-[10px] font-medium uppercase tracking-wide text-muted">Min load</span>
            <span className="ml-2 text-sm font-medium tabular-nums">
              {sim.min_amp_load_ohm.toFixed(1)} Ω @ {sim.min_amp_load_at_hz.toFixed(0)} Hz
            </span>
          </div>
          <div className="card px-3 py-1.5">
            <span className="text-[10px] font-medium uppercase tracking-wide text-muted">Null depth</span>
            <span className="ml-2 text-sm font-medium tabular-nums">{sim.null_depth_db.toFixed(1)} dB</span>
          </div>
          {sim.warnings.map((w) => (
            <div key={w} className="flex items-center gap-1.5 rounded-lg border border-warning/40 px-3 py-1.5 text-xs text-warning">
              <span aria-hidden>⚠</span> {w.split(': ')[1] ?? w}
            </div>
          ))}
        </div>
      )}
      {simError && <p className="mb-4 text-sm text-critical">{(simError as Error).message}</p>}
      {!readyWays && (
        <p className="mb-4 text-sm text-muted">
          Give every way a source (a project design, or an FRD + ZMA measurement pair) to simulate.
        </p>
      )}

      <div className="grid gap-4 lg:grid-cols-[360px_1fr]">
        <div className="flex flex-col gap-4">
          {ways.map((way, i) => (
            <section key={i} className="card p-4">
              <div className="mb-2 flex items-center justify-between">
                <input
                  className="bg-transparent text-sm font-semibold focus:outline-none"
                  value={way.name}
                  onChange={(e) => patchWay(i, { ...way, name: e.target.value })}
                />
                {ways.length > 1 && (
                  <button
                    className="text-xs text-muted hover:text-critical"
                    onClick={() => { setWays(ways.filter((_, k) => k !== i)); setDirty(true) }}
                  >
                    Remove way
                  </button>
                )}
              </div>

              <Field label="Source">
                <select
                  className="input py-1.5 text-xs"
                  value={way.source.type}
                  onChange={(e) => {
                    const type = e.target.value as XoverWaySource['type']
                    patchWay(i, {
                      ...way,
                      source: type === 'design'
                        ? { type: 'design', design_id: '' }
                        : { type: 'measurement', frd_id: '', zma_id: '' },
                    })
                  }}
                >
                  <option value="design">Box design (simulated)</option>
                  <option value="measurement">Measurements (FRD + ZMA)</option>
                </select>
              </Field>

              {way.source.type === 'design' ? (
                <div className="mt-2">
                  <select
                    className="input py-1.5 text-xs"
                    value={way.source.design_id}
                    onChange={(e) => patchWay(i, { ...way, source: { type: 'design', design_id: e.target.value } })}
                  >
                    <option value="" disabled>Pick a design…</option>
                    {designs?.map((d) => (
                      <option key={d.id} value={d.id}>{d.name}</option>
                    ))}
                  </select>
                </div>
              ) : (
                <div className="mt-2 grid grid-cols-2 gap-2">
                  <select
                    className="input py-1.5 text-xs"
                    value={way.source.frd_id}
                    onChange={(e) => patchWay(i, { ...way, source: { ...way.source, frd_id: e.target.value } as XoverWaySource })}
                  >
                    <option value="" disabled>FRD…</option>
                    {frds.map((mm) => (
                      <option key={mm.id} value={mm.id}>{mm.driver}: {mm.name}</option>
                    ))}
                  </select>
                  <select
                    className="input py-1.5 text-xs"
                    value={way.source.zma_id}
                    onChange={(e) => patchWay(i, { ...way, source: { ...way.source, zma_id: e.target.value } as XoverWaySource })}
                  >
                    <option value="" disabled>ZMA…</option>
                    {zmas.map((mm) => (
                      <option key={mm.id} value={mm.id}>{mm.driver}: {mm.name}</option>
                    ))}
                  </select>
                </div>
              )}

              <div className="mt-3 flex items-center gap-4">
                <label className="flex items-center gap-1.5 text-xs text-ink-2">
                  <input
                    type="checkbox"
                    checked={way.inverted}
                    onChange={(e) => patchWay(i, { ...way, inverted: e.target.checked })}
                  />
                  Invert polarity
                </label>
                <div className="flex flex-1 items-center gap-2">
                  <span className="text-xs text-muted">Trim</span>
                  <NumberInput
                    value={way.level_db} step={0.5} suffix="dB"
                    onChange={(level_db) => patchWay(i, { ...way, level_db })}
                  />
                </div>
              </div>

              <div className="mt-3 border-t border-hairline pt-3">
                <p className="label">Filter network</p>
                <GeneratePanel onApply={(network) => patchWay(i, { ...way, network })} />
                <div className="mt-2">
                  <NetworkEditor network={way.network} onChange={(network) => patchWay(i, { ...way, network })} />
                </div>
              </div>
            </section>
          ))}

          {ways.length < 4 && (
            <button
              className="btn-ghost"
              onClick={() => { setWays([...ways, emptyWay(ways.length + 1)]); setDirty(true) }}
            >
              Add way
            </button>
          )}

          <section className="card p-4">
            <h2 className="mb-2 text-sm font-semibold">Upload measurement</h2>
            <MeasurementUpload />
          </section>
        </div>

        <div className="flex min-w-0 flex-col gap-4">
          <ResponseChart title="Filtered responses + summed" unit="dB SPL" series={chartSeries} height={300} />
          <ResponseChart title="Reverse null (last way inverted)" unit="dB SPL" series={nullSeries} />
          {sim && (
            <ResponseChart
              title="Amplifier load" unit="Ω"
              series={[{ name: 'Load', color: SERIES_COLORS[2], freqHz: sim.freq_hz, values: sim.amp_load_ohm }]}
              refLine={3} refLineLabel="amp stress"
            />
          )}
        </div>
      </div>
    </div>
  )
}
