import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import {
  useComparisons, useCreateDesign, useCreateXover, useDeleteComparison,
  useDeleteDesign, useDeleteXover, useDesigns, useDrivers, useProject, useXovers,
} from '../api/hooks'
import { defaultBox } from '../state/editor'
import { EmptyState, Field, Spinner } from '../components/ui'

import type { BoxSpec } from '../api/types'

function boxSummary(box: BoxSpec) {
  switch (box.type) {
    case 'ported':
      return `Ported ${box.vb_l} L @ ${box.fb_hz} Hz`
    case 'tl': {
      const len = box.segments.reduce((sum, s) => sum + s.length_mm, 0) / 1000
      return `Transmission line ${len.toFixed(2)} m (${box.end})`
    }
    default:
      return `Sealed ${box.vb_l} L`
  }
}

export function ProjectOverview() {
  const { projectId = '' } = useParams()
  const { data: project } = useProject(projectId)
  const { data: designs, isLoading } = useDesigns(projectId)
  const { data: comparisons } = useComparisons(projectId)
  const { data: xovers } = useXovers(projectId)
  const { data: drivers } = useDrivers()
  const createDesign = useCreateDesign(projectId)
  const createXover = useCreateXover(projectId)
  const delDesign = useDeleteDesign(projectId)
  const delComparison = useDeleteComparison(projectId)
  const delXover = useDeleteXover(projectId)
  const navigate = useNavigate()

  const [showForm, setShowForm] = useState(false)
  const [name, setName] = useState('')
  const [driverId, setDriverId] = useState('')

  return (
    <div>
      <nav className="mb-1 text-xs text-muted">
        <Link to="/" className="hover:text-ink-2">Projects</Link> /
      </nav>
      <div className="mb-5 flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">{project?.name ?? '…'}</h1>
          {project?.description && <p className="mt-0.5 text-sm text-muted">{project.description}</p>}
        </div>
        <button className="btn-primary" onClick={() => setShowForm((v) => !v)}>New design</button>
      </div>

      {showForm && (
        <form
          className="card mb-5 flex flex-col gap-4 p-5 sm:flex-row sm:items-end"
          onSubmit={(e) => {
            e.preventDefault()
            if (!driverId) return
            createDesign.mutate(
              { name, driver_id: driverId, box: defaultBox },
              { onSuccess: (d) => navigate(`/projects/${projectId}/designs/${d.id}`) },
            )
          }}
        >
          <div className="flex-1">
            <Field label="Design name">
              <input className="input" required value={name} onChange={(e) => setName(e.target.value)} autoFocus />
            </Field>
          </div>
          <div className="flex-1">
            <Field label="Driver">
              <select className="input" required value={driverId} onChange={(e) => setDriverId(e.target.value)}>
                <option value="" disabled>Pick a driver…</option>
                {drivers?.map((d) => (
                  <option key={d.id} value={d.id}>
                    {d.manufacturer} {d.name}
                  </option>
                ))}
              </select>
            </Field>
          </div>
          <button className="btn-primary" type="submit" disabled={createDesign.isPending}>Create</button>
        </form>
      )}

      {isLoading ? (
        <div className="flex justify-center py-12"><Spinner /></div>
      ) : !designs?.length ? (
        <EmptyState title="No designs yet" hint="A design pairs a driver with an enclosure. Create one to start simulating." />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {designs.map((d) => (
            <Link
              key={d.id}
              to={`/projects/${projectId}/designs/${d.id}`}
              className="card group p-5 transition-colors hover:border-accent/40"
            >
              <div className="flex items-start justify-between gap-2">
                <h2 className="font-medium group-hover:text-accent">{d.name}</h2>
                {d.final_variation_id && (
                  <span className="rounded-full border border-good/40 px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-good">
                    Final picked
                  </span>
                )}
              </div>
              <p className="mt-1 text-sm text-ink-2">{boxSummary(d.box)}</p>
              <div className="mt-3 flex items-center justify-between">
                <p className="text-xs text-muted">Updated {new Date(d.updated_at).toLocaleDateString()}</p>
                <button
                  className="text-xs text-muted opacity-0 transition-opacity hover:text-critical group-hover:opacity-100"
                  onClick={(e) => {
                    e.preventDefault()
                    if (confirm(`Delete design "${d.name}"?`)) delDesign.mutate(d.id)
                  }}
                >
                  Delete
                </button>
              </div>
            </Link>
          ))}
        </div>
      )}

      <div className="mb-3 mt-8 flex items-center justify-between">
        <h2 className="text-base font-medium">Crossovers</h2>
        <button
          className="btn-ghost px-3 py-1.5 text-xs"
          onClick={() =>
            createXover.mutate(
              { name: 'New crossover', config: { schema_version: 1, ways: [] } },
              { onSuccess: (x) => navigate(`/projects/${projectId}/xover/${x.id}`) },
            )
          }
        >
          New crossover
        </button>
      </div>
      {!xovers?.length ? (
        <p className="text-sm text-muted">
          None yet — a crossover splits the signal between drivers (woofer/tweeter) with passive filters.
        </p>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {xovers.map((x) => (
            <Link
              key={x.id}
              to={`/projects/${projectId}/xover/${x.id}`}
              className="card group flex items-center justify-between p-4 transition-colors hover:border-accent/40"
            >
              <div>
                <p className="text-sm font-medium group-hover:text-accent">{x.name}</p>
                <p className="text-xs text-muted">{x.config.ways?.length ?? 0} ways</p>
              </div>
              <button
                className="text-xs text-muted opacity-0 transition-opacity hover:text-critical group-hover:opacity-100"
                onClick={(e) => {
                  e.preventDefault()
                  if (confirm(`Delete crossover "${x.name}"?`)) delXover.mutate(x.id)
                }}
              >
                Delete
              </button>
            </Link>
          ))}
        </div>
      )}

      <h2 className="mb-3 mt-8 text-base font-medium">Saved comparisons</h2>
      {!comparisons?.length ? (
        <p className="text-sm text-muted">
          None yet — open a design, save a few variations, and compare them side by side.
        </p>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {comparisons.map((c) => (
            <Link
              key={c.id}
              to={`/projects/${projectId}/compare?v=${c.variation_ids.join(',')}`}
              className="card group flex items-center justify-between p-4 transition-colors hover:border-accent/40"
            >
              <div>
                <p className="text-sm font-medium group-hover:text-accent">{c.name}</p>
                <p className="text-xs text-muted">{c.variation_ids.length} variations</p>
              </div>
              <button
                className="text-xs text-muted opacity-0 transition-opacity hover:text-critical group-hover:opacity-100"
                onClick={(e) => {
                  e.preventDefault()
                  if (confirm(`Delete comparison "${c.name}"?`)) delComparison.mutate(c.id)
                }}
              >
                Delete
              </button>
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}
