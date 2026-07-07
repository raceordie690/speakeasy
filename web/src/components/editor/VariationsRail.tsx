import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  useCreateVariation, useDeleteVariation, useFinalizeDesign,
  useRestoreVariation, useVariations,
} from '../../api/hooks'
import type { Design } from '../../api/types'
import { useEditor } from '../../state/editor'

import type { BoxSpec } from '../../api/types'

function boxChip(box: BoxSpec) {
  switch (box.type) {
    case 'ported':
      return `ported ${box.vb_l} L @ ${box.fb_hz} Hz`
    case 'tl': {
      const len = box.segments.reduce((sum, s) => sum + s.length_mm, 0) / 1000
      return `TL ${len.toFixed(2)} m, ${box.end}`
    }
    default:
      return `sealed ${box.vb_l} L`
  }
}

export function VariationsRail({
  design, projectId, canSnapshot,
}: {
  design: Design
  projectId: string
  canSnapshot: boolean
}) {
  const { data: variations } = useVariations(design.id)
  const createVariation = useCreateVariation(design.id)
  const deleteVariation = useDeleteVariation(design.id)
  const restoreVariation = useRestoreVariation(design.id)
  const finalize = useFinalizeDesign()
  const { dirty, restoredFrom, setRestoredFrom, load } = useEditor()
  const navigate = useNavigate()

  const [label, setLabel] = useState('')
  const [selected, setSelected] = useState<string[]>([])

  const toggle = (id: string) =>
    setSelected((cur) => (cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id]))

  return (
    <section className="card flex h-full flex-col p-4">
      <h2 className="mb-3 text-sm font-semibold">Variations</h2>

      <form
        className="mb-3 flex gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          createVariation.mutate(
            { label, created_from_variation_id: restoredFrom ?? undefined },
            {
              onSuccess: () => {
                setLabel('')
                setRestoredFrom(null)
              },
            },
          )
        }}
      >
        <input
          className="input"
          placeholder="Label this state…"
          required
          value={label}
          onChange={(e) => setLabel(e.target.value)}
        />
        <button
          className="btn-primary shrink-0"
          type="submit"
          disabled={createVariation.isPending || !canSnapshot}
          title={
            canSnapshot
              ? 'Snapshot the saved design as an immutable variation'
              : dirty
                ? 'Save the design first — variations snapshot saved state'
                : 'Save custom driver parameters first'
          }
        >
          Save
        </button>
      </form>
      {!canSnapshot && (
        <p className="mb-3 text-xs text-warning">
          {dirty ? 'Unsaved changes — save the design before snapshotting.' : 'Save the edited driver parameters first.'}
        </p>
      )}

      <div className="flex-1 space-y-2 overflow-y-auto">
        {!variations?.length && (
          <p className="text-xs text-muted">
            No variations yet. Tune the design, then save labeled snapshots to compare
            alternatives before picking a final.
          </p>
        )}
        {variations?.map((v) => {
          const isFinal = design.final_variation_id === v.id
          return (
            <div key={v.id} className={`rounded-lg border p-3 ${isFinal ? 'border-good/50' : 'border-hairline'}`}>
              <div className="flex items-start justify-between gap-2">
                <label className="flex cursor-pointer items-start gap-2">
                  <input
                    type="checkbox"
                    className="mt-0.5 accent-[#3987e5]"
                    checked={selected.includes(v.id)}
                    onChange={() => toggle(v.id)}
                  />
                  <span>
                    <span className="block text-sm font-medium leading-tight">{v.label}</span>
                    <span className="mt-0.5 block text-xs text-muted">{boxChip(v.box_snapshot)}</span>
                  </span>
                </label>
                {isFinal && (
                  <span className="shrink-0 rounded-full border border-good/40 px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-good">
                    Final
                  </span>
                )}
              </div>
              <div className="mt-2 flex gap-3 text-xs">
                <button
                  className="text-accent hover:underline"
                  onClick={() =>
                    restoreVariation.mutate(v.id, {
                      onSuccess: (d) => {
                        load(d.id, d.name, d.driver_id, {
                          fs_hz: v.driver_snapshot.fs_hz, qes: v.driver_snapshot.qes,
                          qms: v.driver_snapshot.qms, vas_l: v.driver_snapshot.vas_l,
                          re_ohm: v.driver_snapshot.re_ohm, le_mh: v.driver_snapshot.le_mh,
                          sd_cm2: v.driver_snapshot.sd_cm2, xmax_mm: v.driver_snapshot.xmax_mm,
                        }, d.box)
                        setRestoredFrom(v.id)
                      },
                    })
                  }
                >
                  Restore
                </button>
                <button
                  className="text-ink-2 hover:underline"
                  onClick={() => finalize.mutate({ designId: design.id, variationId: isFinal ? null : v.id })}
                >
                  {isFinal ? 'Unmark final' : 'Mark final'}
                </button>
                <button
                  className="ml-auto text-muted hover:text-critical"
                  onClick={() => {
                    if (confirm(`Delete variation "${v.label}"?`)) deleteVariation.mutate(v.id)
                  }}
                >
                  Delete
                </button>
              </div>
            </div>
          )
        })}
      </div>

      <button
        className="btn-primary mt-3"
        disabled={selected.length < 1}
        onClick={() => navigate(`/projects/${projectId}/compare?v=${selected.join(',')}`)}
      >
        Compare {selected.length > 0 && `(${selected.length})`}
      </button>
    </section>
  )
}
