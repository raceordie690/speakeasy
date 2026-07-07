import { create } from 'zustand'
import type { BoxSpec, DriverParams } from '../api/types'

/** The design editor's in-flight (unsaved) state — the only client state that
 * lives outside TanStack Query. */
interface EditorState {
  designId: string | null
  name: string
  driverId: string
  driver: DriverParams
  box: BoxSpec
  /** Variation the current state was restored from (lineage for next save). */
  restoredFrom: string | null
  dirty: boolean

  load: (designId: string, name: string, driverId: string, driver: DriverParams, box: BoxSpec) => void
  setName: (name: string) => void
  setDriver: (driverId: string, driver: DriverParams) => void
  patchDriver: (patch: Partial<DriverParams>) => void
  setBox: (box: BoxSpec) => void
  setRestoredFrom: (id: string | null) => void
  markSaved: () => void
}

export const defaultDriver: DriverParams = {
  fs_hz: 37.3, qes: 0.48, qms: 2.13, vas_l: 23.5,
  re_ohm: 6.2, le_mh: 0.88, sd_cm2: 137, xmax_mm: 6.2,
}

export const defaultBox: BoxSpec = { type: 'sealed', schema_version: 1, vb_l: 20 }

export const useEditor = create<EditorState>((set) => ({
  designId: null,
  name: '',
  driverId: '',
  driver: defaultDriver,
  box: defaultBox,
  restoredFrom: null,
  dirty: false,

  load: (designId, name, driverId, driver, box) =>
    set({ designId, name, driverId, driver, box, restoredFrom: null, dirty: false }),
  setName: (name) => set({ name, dirty: true }),
  setDriver: (driverId, driver) => set({ driverId, driver, dirty: true }),
  patchDriver: (patch) => set((s) => ({ driver: { ...s.driver, ...patch }, dirty: true })),
  setBox: (box) => set({ box, dirty: true }),
  setRestoredFrom: (restoredFrom) => set({ restoredFrom }),
  markSaved: () => set({ dirty: false }),
}))
