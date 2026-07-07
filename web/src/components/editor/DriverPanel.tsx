import { useMemo, useState } from 'react'
import { useAssistantStatus, useCreateDriver, useDrivers } from '../../api/hooks'
import type { Driver, DriverParams } from '../../api/types'
import { useEditor } from '../../state/editor'
import { Field, NumberInput } from '../ui'
import { ExtractDialog } from './ExtractDialog'

const PARAM_FIELDS: { key: keyof DriverParams; label: string; suffix: string; step?: number }[] = [
  { key: 'fs_hz', label: 'Fs', suffix: 'Hz', step: 0.1 },
  { key: 'qes', label: 'Qes', suffix: '', step: 0.01 },
  { key: 'qms', label: 'Qms', suffix: '', step: 0.01 },
  { key: 'vas_l', label: 'Vas', suffix: 'L', step: 0.1 },
  { key: 're_ohm', label: 'Re', suffix: 'Ω', step: 0.1 },
  { key: 'le_mh', label: 'Le', suffix: 'mH', step: 0.01 },
  { key: 'sd_cm2', label: 'Sd', suffix: 'cm²', step: 1 },
  { key: 'xmax_mm', label: 'Xmax', suffix: 'mm', step: 0.1 },
]

export function paramsMatchDriver(params: DriverParams, driver: Driver | undefined): boolean {
  if (!driver) return false
  return PARAM_FIELDS.every(({ key }) => params[key] === driver[key])
}

export function DriverPanel() {
  const { driverId, driver, setDriver, patchDriver } = useEditor()
  const { data: drivers } = useDrivers()
  const { data: assistantStatus } = useAssistantStatus()
  const createDriver = useCreateDriver()
  const [customName, setCustomName] = useState('')
  const [showSaveCustom, setShowSaveCustom] = useState(false)
  const [showExtract, setShowExtract] = useState(false)

  const selected = useMemo(() => drivers?.find((d) => d.id === driverId), [drivers, driverId])
  const modified = !paramsMatchDriver(driver, selected)

  return (
    <section className="card p-4">
      <div className="mb-3 flex items-center justify-between">
        <h2 className="text-sm font-semibold">Driver</h2>
        {modified && (
          <span className="rounded-full border border-warning/40 px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-warning">
            ⚠ Unsaved params
          </span>
        )}
      </div>

      <Field label="Pick from library">
        <select
          className="input"
          value={modified ? '' : driverId}
          onChange={(e) => {
            const d = drivers?.find((x) => x.id === e.target.value)
            if (d) {
              setDriver(d.id, {
                fs_hz: d.fs_hz, qes: d.qes, qms: d.qms, vas_l: d.vas_l,
                re_ohm: d.re_ohm, le_mh: d.le_mh, sd_cm2: d.sd_cm2, xmax_mm: d.xmax_mm,
              })
              setShowSaveCustom(false)
            }
          }}
        >
          <option value="" disabled>
            {modified ? 'Custom parameters…' : 'Pick a driver…'}
          </option>
          <optgroup label="Library">
            {drivers?.filter((d) => d.source === 'seed').map((d) => (
              <option key={d.id} value={d.id}>{d.manufacturer} {d.name}</option>
            ))}
          </optgroup>
          <optgroup label="My drivers">
            {drivers?.filter((d) => d.source === 'user').map((d) => (
              <option key={d.id} value={d.id}>{d.manufacturer} {d.name}</option>
            ))}
          </optgroup>
        </select>
      </Field>

      {assistantStatus?.configured && (
        <button className="btn-ghost mt-3 w-full" onClick={() => setShowExtract(true)}>
          Extract from datasheet…
        </button>
      )}
      {showExtract && <ExtractDialog onClose={() => setShowExtract(false)} />}

      <div className="mt-3 grid grid-cols-2 gap-3">
        {PARAM_FIELDS.map(({ key, label, suffix, step }) => (
          <Field key={key} label={label}>
            <NumberInput
              value={driver[key]}
              step={step}
              min={0}
              suffix={suffix}
              onChange={(v) => patchDriver({ [key]: v })}
            />
          </Field>
        ))}
      </div>

      {modified && (
        <div className="mt-3 border-t border-hairline pt-3">
          <p className="mb-2 text-xs text-muted">
            Edited parameters simulate live, but variations snapshot the saved driver.
            Save these values as a driver to use them in saved work.
          </p>
          {showSaveCustom ? (
            <form
              className="flex gap-2"
              onSubmit={(e) => {
                e.preventDefault()
                createDriver.mutate(
                  { ...driver, name: customName, manufacturer: 'Custom' },
                  {
                    onSuccess: (d) => {
                      setDriver(d.id, driver)
                      setShowSaveCustom(false)
                      setCustomName('')
                    },
                  },
                )
              }}
            >
              <input
                className="input" placeholder="Driver name" required
                value={customName} onChange={(e) => setCustomName(e.target.value)} autoFocus
              />
              <button className="btn-primary shrink-0" type="submit" disabled={createDriver.isPending}>
                Save
              </button>
            </form>
          ) : (
            <button className="btn-ghost w-full" onClick={() => setShowSaveCustom(true)}>
              Save as my driver…
            </button>
          )}
        </div>
      )}
    </section>
  )
}
