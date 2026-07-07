import { useState } from 'react'
import { useExtractDatasheet } from '../../api/hooks'
import type { DriverDraft } from '../../api/types'
import { useEditor } from '../../state/editor'
import { ErrorText, Field, Spinner } from '../ui'

/** Upload a datasheet PDF (or paste a URL); Claude extracts the T/S
 * parameters into the editor form as an unsaved draft for review. */
export function ExtractDialog({ onClose }: { onClose: () => void }) {
  const extract = useExtractDatasheet()
  const { setDriver } = useEditor()
  const [url, setUrl] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [draft, setDraft] = useState<DriverDraft | null>(null)

  const applyDraft = (d: DriverDraft) => {
    setDriver('', {
      fs_hz: d.fs_hz, qes: d.qes, qms: d.qms, vas_l: d.vas_l,
      re_ohm: d.re_ohm, le_mh: d.le_mh, sd_cm2: d.sd_cm2, xmax_mm: d.xmax_mm,
    })
    onClose()
  }

  const missing = draft
    ? (['fs_hz', 'qes', 'qms', 'vas_l', 're_ohm', 'sd_cm2'] as const).filter((k) => !draft[k])
    : []

  return (
    <div className="fixed inset-0 z-20 flex items-center justify-center bg-black/60 p-4" role="dialog" aria-modal>
      <div className="card w-full max-w-md p-5">
        <div className="mb-3 flex items-center justify-between">
          <h2 className="text-sm font-semibold">Extract from datasheet</h2>
          <button className="text-muted hover:text-ink" onClick={onClose} aria-label="Close">✕</button>
        </div>

        {!draft ? (
          <form
            className="flex flex-col gap-3"
            onSubmit={(e) => {
              e.preventDefault()
              extract.mutate(
                file ? { file } : { url },
                { onSuccess: (r) => setDraft(r.draft) },
              )
            }}
          >
            <Field label="Datasheet PDF">
              <input
                className="input"
                type="file"
                accept="application/pdf"
                onChange={(e) => setFile(e.target.files?.[0] ?? null)}
              />
            </Field>
            <p className="text-center text-xs text-muted">— or —</p>
            <Field label="Datasheet URL">
              <input
                className="input" type="url" placeholder="https://…/datasheet.pdf"
                value={url} onChange={(e) => setUrl(e.target.value)} disabled={!!file}
              />
            </Field>
            <ErrorText>{extract.error ? (extract.error as Error).message : null}</ErrorText>
            <button className="btn-primary" type="submit" disabled={extract.isPending || (!file && !url)}>
              {extract.isPending ? (
                <>
                  <Spinner /> Reading datasheet… (can take a minute)
                </>
              ) : (
                'Extract parameters'
              )}
            </button>
          </form>
        ) : draft.not_a_datasheet ? (
          <div className="flex flex-col gap-3">
            <p className="text-sm text-warning">
              That document doesn’t look like a driver datasheet.
            </p>
            {draft.notes && <p className="text-xs text-muted">{draft.notes}</p>}
            <button className="btn-ghost" onClick={() => setDraft(null)}>Try another document</button>
          </div>
        ) : (
          <div className="flex flex-col gap-3">
            <p className="text-sm">
              Found <span className="font-medium">{draft.manufacturer} {draft.name}</span>
            </p>
            <div className="grid grid-cols-2 gap-x-4 gap-y-1 text-xs">
              {(
                [
                  ['Fs', draft.fs_hz, 'Hz', 'fs_hz'],
                  ['Qes', draft.qes, '', 'qes'],
                  ['Qms', draft.qms, '', 'qms'],
                  ['Vas', draft.vas_l, 'L', 'vas_l'],
                  ['Re', draft.re_ohm, 'Ω', 're_ohm'],
                  ['Le', draft.le_mh, 'mH', 'le_mh'],
                  ['Sd', draft.sd_cm2, 'cm²', 'sd_cm2'],
                  ['Xmax', draft.xmax_mm, 'mm', 'xmax_mm'],
                ] as const
              ).map(([label, value, unit, key]) => (
                <div key={label} className="flex justify-between border-b border-hairline py-1">
                  <span className="text-muted">
                    {label}
                    {draft.citations[key] ? (
                      <span className="ml-1 text-[10px]" title={`Datasheet page ${draft.citations[key]}`}>
                        p.{draft.citations[key]}
                      </span>
                    ) : null}
                  </span>
                  <span className={`tabular-nums ${value ? '' : 'text-critical'}`}>
                    {value ? `${value} ${unit}` : 'not found'}
                  </span>
                </div>
              ))}
            </div>
            {draft.notes && <p className="text-xs text-muted">{draft.notes}</p>}
            {missing.length > 0 && (
              <p className="text-xs text-warning">
                ⚠ Missing required values ({missing.join(', ')}) — fill them in manually after applying.
              </p>
            )}
            <div className="flex gap-2">
              <button className="btn-primary flex-1" onClick={() => applyDraft(draft)}>
                Apply to editor
              </button>
              <button className="btn-ghost" onClick={() => setDraft(null)}>Back</button>
            </div>
            <p className="text-xs text-muted">
              Values fill the driver form as an unsaved draft — review them, then “Save as my driver”.
            </p>
          </div>
        )}
      </div>
    </div>
  )
}
