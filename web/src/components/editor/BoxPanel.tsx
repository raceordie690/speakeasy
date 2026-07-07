import { useState } from 'react'
import { useSuggest } from '../../api/hooks'
import type { BoxSpec, SimSummary, Suggestion, TLSegment } from '../../api/types'
import { useEditor } from '../../state/editor'
import { Field, NumberInput } from '../ui'

const BOX_TYPES = ['sealed', 'ported', 'tl'] as const
const TYPE_LABEL: Record<(typeof BOX_TYPES)[number], string> = {
  sealed: 'Sealed', ported: 'Ported', tl: 'TL',
}

const defaultSegment: TLSegment = {
  length_mm: 800, area_start_cm2: 300, area_end_cm2: 300, stuffing_rayls_per_m: 400,
}

function switchBoxType(current: BoxSpec, t: (typeof BOX_TYPES)[number]): BoxSpec {
  const vb = 'vb_l' in current ? current.vb_l : 30
  switch (t) {
    case 'sealed':
      return { type: 'sealed', schema_version: 1, vb_l: vb }
    case 'ported':
      return { type: 'ported', schema_version: 1, vb_l: vb, fb_hz: 30, port: { diameter_mm: 75, count: 1 } }
    case 'tl':
      return { type: 'tl', schema_version: 1, end: 'open', segments: [{ ...defaultSegment }] }
  }
}

function suggestionSummary(s: Suggestion): string {
  const parts = [`F3 ${s.summary.f3_hz.toFixed(1)} Hz`]
  if (s.summary.qtc !== undefined) parts.push(`Qtc ${s.summary.qtc.toFixed(2)}`)
  if ('vb_l' in s.box) parts.push(`${s.box.vb_l.toFixed(1)} L`)
  if (s.box.type === 'ported') parts.push(`Fb ${s.box.fb_hz.toFixed(1)} Hz`)
  return parts.join(' · ')
}

export function BoxPanel({ summary }: { summary?: SimSummary }) {
  const { box, setBox, driver } = useEditor()
  const suggest = useSuggest()
  const [suggestions, setSuggestions] = useState<Suggestion[] | null>(null)

  return (
    <section className="card p-4">
      <h2 className="mb-3 text-sm font-semibold">Enclosure</h2>

      <div className="mb-4 grid grid-cols-3 gap-1 rounded-lg bg-raised p-1" role="tablist" aria-label="Box type">
        {BOX_TYPES.map((t) => (
          <button
            key={t}
            role="tab"
            aria-selected={box.type === t}
            className={`rounded-md px-3 py-1.5 text-sm font-medium transition-colors ${
              box.type === t ? 'bg-accent text-white' : 'text-ink-2 hover:text-ink'
            }`}
            onClick={() => {
              if (t !== box.type) {
                setBox(switchBoxType(box, t))
                setSuggestions(null)
              }
            }}
          >
            {TYPE_LABEL[t]}
          </button>
        ))}
      </div>

      <div className="flex flex-col gap-3">
        {box.type !== 'tl' && (
          <Field label="Net volume Vb">
            <NumberInput
              value={box.vb_l} step={0.5} min={0.1} suffix="L"
              onChange={(vb_l) => setBox({ ...box, vb_l })}
            />
          </Field>
        )}

        {box.type === 'ported' && (
          <>
            <Field label="Tuning frequency Fb">
              <NumberInput
                value={box.fb_hz} step={0.5} min={10} suffix="Hz"
                onChange={(fb_hz) => setBox({ ...box, fb_hz })}
              />
            </Field>
            <div className="grid grid-cols-2 gap-3">
              <Field label="Port diameter">
                <NumberInput
                  value={box.port.diameter_mm} step={1} min={10} suffix="mm"
                  onChange={(diameter_mm) => setBox({ ...box, port: { ...box.port, diameter_mm } })}
                />
              </Field>
              <Field label="Port count">
                <NumberInput
                  value={box.port.count} step={1} min={1} max={8}
                  onChange={(count) => setBox({ ...box, port: { ...box.port, count: Math.round(count) } })}
                />
              </Field>
            </div>
            {summary?.port_length_mm !== undefined && (
              <p className={`text-xs ${summary.port_length_mm <= 0 ? 'text-critical' : 'text-muted'}`}>
                {summary.port_length_mm <= 0
                  ? '⚠ Unbuildable: tuning needs negative port length'
                  : `Computed port length: ${summary.port_length_mm.toFixed(0)} mm each`}
              </p>
            )}
          </>
        )}

        {box.type === 'sealed' && summary?.qtc !== undefined && (
          <p className="text-xs text-muted">
            Qtc {summary.qtc.toFixed(3)} · Fc {summary.fc_hz?.toFixed(1)} Hz
          </p>
        )}

        {box.type === 'tl' && (
          <>
            <div className="flex flex-col gap-3">
              {box.segments.map((seg, i) => (
                <div key={i} className="rounded-lg border border-hairline p-3">
                  <div className="mb-2 flex items-center justify-between">
                    <span className="text-xs font-medium text-ink-2">
                      Segment {i + 1}{i === 0 ? ' (driver end)' : ''}
                      {i === box.segments.length - 1 && box.end === 'open' ? ' → terminus' : ''}
                    </span>
                    {box.segments.length > 1 && (
                      <button
                        className="text-xs text-muted hover:text-critical"
                        onClick={() => setBox({ ...box, segments: box.segments.filter((_, k) => k !== i) })}
                      >
                        Remove
                      </button>
                    )}
                  </div>
                  <div className="grid grid-cols-2 gap-2">
                    <Field label="Length">
                      <NumberInput
                        value={seg.length_mm} step={10} min={10} suffix="mm"
                        onChange={(length_mm) => {
                          const segments = box.segments.slice()
                          segments[i] = { ...seg, length_mm }
                          setBox({ ...box, segments })
                        }}
                      />
                    </Field>
                    <Field label="Stuffing">
                      <NumberInput
                        value={seg.stuffing_rayls_per_m} step={50} min={0} suffix="ry/m"
                        onChange={(stuffing_rayls_per_m) => {
                          const segments = box.segments.slice()
                          segments[i] = { ...seg, stuffing_rayls_per_m }
                          setBox({ ...box, segments })
                        }}
                      />
                    </Field>
                    <Field label="Area start">
                      <NumberInput
                        value={seg.area_start_cm2} step={10} min={1} suffix="cm²"
                        onChange={(area_start_cm2) => {
                          const segments = box.segments.slice()
                          segments[i] = { ...seg, area_start_cm2 }
                          setBox({ ...box, segments })
                        }}
                      />
                    </Field>
                    <Field label="Area end">
                      <NumberInput
                        value={seg.area_end_cm2} step={10} min={1} suffix="cm²"
                        onChange={(area_end_cm2) => {
                          const segments = box.segments.slice()
                          segments[i] = { ...seg, area_end_cm2 }
                          setBox({ ...box, segments })
                        }}
                      />
                    </Field>
                  </div>
                </div>
              ))}
            </div>
            <div className="flex items-center justify-between gap-2">
              <button
                className="btn-ghost flex-1"
                disabled={box.segments.length >= 8}
                onClick={() => {
                  const last = box.segments[box.segments.length - 1]
                  setBox({
                    ...box,
                    segments: [...box.segments, { ...defaultSegment, area_start_cm2: last.area_end_cm2, area_end_cm2: last.area_end_cm2 }],
                  })
                }}
              >
                Add segment
              </button>
              <button
                className="btn-ghost flex-1"
                onClick={() => setBox({ ...box, end: box.end === 'open' ? 'closed' : 'open' })}
              >
                End: {box.end}
              </button>
            </div>
            {summary?.tl_quarter_wave_hz !== undefined && (
              <p className="text-xs text-muted">
                Line {(summary.tl_length_mm! / 1000).toFixed(2)} m · quarter-wave ≈ {summary.tl_quarter_wave_hz.toFixed(1)} Hz
                {summary.peak_terminus_velocity_ms !== undefined &&
                  ` · terminus peak ${summary.peak_terminus_velocity_ms.toFixed(1)} m/s`}
              </p>
            )}
            <p className="text-xs text-muted">
              Stuffing guide: 0 empty · ~300 light · ~700 medium · ~1500 dense polyfill (rayls/m).
              The driver sits at the line entrance.
            </p>
          </>
        )}

        {box.type !== 'tl' && (
          <div className="border-t border-hairline pt-3">
            <button
              className="btn-ghost w-full"
              disabled={suggest.isPending}
              onClick={() =>
                suggest.mutate(
                  { driver, box_type: box.type as 'sealed' | 'ported' },
                  { onSuccess: (r) => setSuggestions(r.suggestions) },
                )
              }
            >
              {suggest.isPending ? 'Searching alignments…' : 'Suggest alignments'}
            </button>
            {suggestions !== null && suggestions.length === 0 && (
              <p className="mt-2 text-xs text-muted">
                No standard alignment reachable for this driver in a {box.type} box.
              </p>
            )}
            {suggestions?.map((s) => (
              <button
                key={s.label}
                className="mt-2 w-full rounded-lg border border-hairline p-2.5 text-left transition-colors hover:border-accent/40"
                onClick={() => setBox(s.box)}
              >
                <span className="block text-sm font-medium">{s.label}</span>
                <span className="mt-0.5 block text-xs text-muted">{suggestionSummary(s)}</span>
              </button>
            ))}
          </div>
        )}
      </div>
    </section>
  )
}
