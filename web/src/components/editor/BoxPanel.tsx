import type { SimSummary } from '../../api/types'
import { useEditor } from '../../state/editor'
import { Field, NumberInput } from '../ui'

export function BoxPanel({ summary }: { summary?: SimSummary }) {
  const { box, setBox } = useEditor()

  return (
    <section className="card p-4">
      <h2 className="mb-3 text-sm font-semibold">Enclosure</h2>

      <div className="mb-4 grid grid-cols-2 gap-1 rounded-lg bg-raised p-1" role="tablist" aria-label="Box type">
        {(['sealed', 'ported'] as const).map((t) => (
          <button
            key={t}
            role="tab"
            aria-selected={box.type === t}
            className={`rounded-md px-3 py-1.5 text-sm font-medium capitalize transition-colors ${
              box.type === t ? 'bg-accent text-white' : 'text-ink-2 hover:text-ink'
            }`}
            onClick={() => {
              if (t === box.type) return
              setBox(
                t === 'sealed'
                  ? { type: 'sealed', schema_version: 1, vb_l: box.vb_l }
                  : {
                      type: 'ported', schema_version: 1, vb_l: box.vb_l,
                      fb_hz: 30, port: { diameter_mm: 75, count: 1 },
                    },
              )
            }}
          >
            {t}
          </button>
        ))}
      </div>

      <div className="flex flex-col gap-3">
        <Field label="Net volume Vb">
          <NumberInput
            value={box.vb_l} step={0.5} min={0.1} suffix="L"
            onChange={(vb_l) => setBox({ ...box, vb_l })}
          />
        </Field>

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
      </div>
    </section>
  )
}
