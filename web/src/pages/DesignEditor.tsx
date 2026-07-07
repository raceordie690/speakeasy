import { useEffect, useMemo } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useAssistantStatus, useDesign, useDrivers, useSimulate, useUpdateDesign } from '../api/hooks'
import type { SimulateRequest } from '../api/types'
import { ResponseChart, SERIES_COLORS } from '../components/charts/ResponseChart'
import { AssistantPanel } from '../components/editor/AssistantPanel'
import { BoxPanel } from '../components/editor/BoxPanel'
import { DriverPanel, paramsMatchDriver } from '../components/editor/DriverPanel'
import { VariationsRail } from '../components/editor/VariationsRail'
import { Spinner } from '../components/ui'
import { useDebouncedValue } from '../hooks/useDebouncedValue'
import { useEditor } from '../state/editor'

function SummaryChips({ summary }: { summary?: import('../api/types').SimSummary }) {
  if (!summary) return null
  const chips: [string, string][] = [
    ['F3', `${summary.f3_hz.toFixed(1)} Hz`],
    ...(summary.qtc !== undefined ? [['Qtc', summary.qtc.toFixed(3)] as [string, string]] : []),
    ...(summary.fc_hz !== undefined ? [['Fc', `${summary.fc_hz.toFixed(1)} Hz`] as [string, string]] : []),
    ...(summary.fb_hz !== undefined ? [['Fb', `${summary.fb_hz.toFixed(1)} Hz`] as [string, string]] : []),
    ...(summary.tl_quarter_wave_hz !== undefined
      ? [['¼-wave', `${summary.tl_quarter_wave_hz.toFixed(1)} Hz`] as [string, string]]
      : []),
    ['Ripple', `${summary.ripple_db.toFixed(2)} dB`],
    ['Sensitivity', `${summary.ref_spl_db.toFixed(1)} dB @ 2.83 V`],
    ...(summary.max_spl_db_at_xmax !== undefined
      ? [['Max SPL (Xmax)', `${summary.max_spl_db_at_xmax.toFixed(1)} dB`] as [string, string]]
      : []),
  ]
  return (
    <div className="flex flex-wrap gap-2">
      {chips.map(([k, v]) => (
        <div key={k} className="card px-3 py-1.5">
          <span className="text-[10px] font-medium uppercase tracking-wide text-muted">{k}</span>
          <span className="ml-2 text-sm font-medium tabular-nums">{v}</span>
        </div>
      ))}
    </div>
  )
}

export function DesignEditor() {
  const { projectId = '', designId = '' } = useParams()
  const { data: design, isLoading } = useDesign(designId)
  const { data: drivers } = useDrivers()
  const { data: assistantStatus } = useAssistantStatus()
  const assistantConfigured = assistantStatus?.configured ?? false
  const updateDesign = useUpdateDesign()
  const editor = useEditor()

  // Hydrate the editor when a (different) design arrives.
  useEffect(() => {
    if (!design || !drivers || editor.designId === design.id) return
    const d = drivers.find((x) => x.id === design.driver_id)
    editor.load(
      design.id, design.name, design.driver_id,
      d
        ? { fs_hz: d.fs_hz, qes: d.qes, qms: d.qms, vas_l: d.vas_l,
            re_ohm: d.re_ohm, le_mh: d.le_mh, sd_cm2: d.sd_cm2, xmax_mm: d.xmax_mm }
        : editor.driver,
      design.box,
    )
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [design, drivers])

  const simRequest = useMemo<SimulateRequest | null>(() => {
    if (editor.designId !== designId) return null
    return { driver: editor.driver, box: editor.box }
  }, [editor.designId, editor.driver, editor.box, designId])

  const debounced = useDebouncedValue(simRequest, 300)
  const { data: sim, error: simError } = useSimulate(debounced)

  const selectedDriver = drivers?.find((d) => d.id === editor.driverId)
  const driverSaved = paramsMatchDriver(editor.driver, selectedDriver)
  const color = SERIES_COLORS[0]
  const curves = sim?.curves

  const single = (values: number[] | undefined) =>
    curves && values ? [{ name: editor.name, color, freqHz: curves.freq_hz, values }] : []

  if (isLoading || !design) {
    return <div className="flex justify-center py-12"><Spinner /></div>
  }

  return (
    <div>
      <nav className="mb-1 text-xs text-muted">
        <Link to="/" className="hover:text-ink-2">Projects</Link> /{' '}
        <Link to={`/projects/${projectId}`} className="hover:text-ink-2">Project</Link> /
      </nav>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <input
          className="max-w-xs bg-transparent text-xl font-semibold tracking-tight focus:outline-none"
          value={editor.name}
          onChange={(e) => editor.setName(e.target.value)}
          aria-label="Design name"
        />
        <div className="flex items-center gap-2">
          {editor.dirty && <span className="text-xs text-warning">Unsaved changes</span>}
          <button
            className="btn-primary"
            disabled={!editor.dirty || !driverSaved || updateDesign.isPending}
            title={driverSaved ? undefined : 'Save the edited driver parameters as a driver first'}
            onClick={() =>
              updateDesign.mutate(
                { id: design.id, name: editor.name, driver_id: editor.driverId, box: editor.box },
                { onSuccess: () => editor.markSaved() },
              )
            }
          >
            Save design
          </button>
        </div>
      </div>

      {sim && (
        <div className="mb-4 flex flex-wrap items-center gap-2">
          <SummaryChips summary={sim.summary} />
          {sim.warnings.map((w) => (
            <div key={w} className="flex items-center gap-1.5 rounded-lg border border-warning/40 px-3 py-1.5 text-xs text-warning">
              <span aria-hidden>⚠</span> {w.split(': ')[1] ?? w}
            </div>
          ))}
        </div>
      )}
      {simError && (
        <p className="mb-4 text-sm text-critical">Simulation failed: {(simError as Error).message}</p>
      )}

      <div className="grid gap-4 lg:grid-cols-[300px_1fr_280px]">
        <div className="flex flex-col gap-4">
          <DriverPanel />
          <BoxPanel summary={sim?.summary} />
          {assistantConfigured && <AssistantPanel summary={sim?.summary} />}
        </div>

        <div className="flex min-w-0 flex-col gap-4">
          <ResponseChart title="Frequency response (half-space, 1 m, 2.83 V)" unit="dB SPL" series={single(curves?.spl_db)} height={260} />
          <ResponseChart title="Electrical impedance" unit="Ω" series={single(curves?.impedance_ohm)} />
          <ResponseChart
            title="Cone excursion" unit="mm"
            series={single(curves?.excursion_mm)}
            refLine={editor.driver.xmax_mm || undefined}
            refLineLabel="Xmax"
          />
          {editor.box.type === 'ported' && (
            <ResponseChart title="Port air velocity" unit="m/s" series={single(curves?.port_velocity_ms)} refLine={17} refLineLabel="chuffing risk" />
          )}
          {editor.box.type === 'tl' && curves?.terminus_velocity_ms && (
            <ResponseChart title="Terminus air velocity" unit="m/s" series={single(curves.terminus_velocity_ms)} />
          )}
          <ResponseChart title="Group delay" unit="ms" series={single(curves?.group_delay_ms)} />
        </div>

        <VariationsRail design={design} projectId={projectId} canSnapshot={!editor.dirty && driverSaved} />
      </div>
    </div>
  )
}
