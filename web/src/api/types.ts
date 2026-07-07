export interface User {
  id: string
  email: string
  display_name: string
}

export interface DriverParams {
  fs_hz: number
  qes: number
  qms: number
  vas_l: number
  re_ohm: number
  le_mh: number
  sd_cm2: number
  xmax_mm: number
}

export interface Driver extends DriverParams {
  id: string
  source: 'seed' | 'user'
  name: string
  manufacturer: string
  znom_ohm?: number
  pe_w?: number
}

export interface Project {
  id: string
  name: string
  description: string
  created_at: string
  updated_at: string
}

export interface SealedBox {
  type: 'sealed'
  schema_version: 1
  vb_l: number
}

export interface PortedBox {
  type: 'ported'
  schema_version: 1
  vb_l: number
  fb_hz: number
  port: { diameter_mm: number; count: number }
}

export interface TLSegment {
  length_mm: number
  area_start_cm2: number
  area_end_cm2: number
  stuffing_rayls_per_m: number
}

export interface TLBox {
  type: 'tl'
  schema_version: 1
  segments: TLSegment[]
  end: 'open' | 'closed'
}

export type BoxSpec = SealedBox | PortedBox | TLBox

export interface Design {
  id: string
  project_id: string
  name: string
  driver_id: string
  box: BoxSpec
  final_variation_id: string | null
  created_at: string
  updated_at: string
}

export interface Variation {
  id: string
  design_id: string
  label: string
  notes: string
  driver_snapshot: DriverParams & { name: string; manufacturer: string }
  box_snapshot: BoxSpec
  created_from_variation_id: string | null
  created_at: string
}

export interface Comparison {
  id: string
  project_id: string
  name: string
  variation_ids: string[]
  created_at: string
  updated_at: string
}

export interface SimSummary {
  ref_spl_db: number
  f3_hz: number
  ripple_db: number
  qtc?: number
  fc_hz?: number
  fb_hz?: number
  port_length_mm?: number
  peak_port_velocity_ms?: number
  detected_fb_hz?: number
  tl_length_mm?: number
  tl_quarter_wave_hz?: number
  peak_terminus_velocity_ms?: number
  max_spl_db_at_xmax?: number
  peak_excursion_mm: number
  excursion_over_xmax: boolean
}

export interface SimCurves {
  freq_hz: number[]
  spl_db: number[]
  impedance_ohm: number[]
  impedance_phase_deg: number[]
  excursion_mm: number[]
  port_velocity_ms?: number[]
  terminus_velocity_ms?: number[]
  group_delay_ms: number[]
}

export interface Suggestion {
  label: string
  box: BoxSpec
  summary: SimSummary
}

export interface DriverDraft extends DriverParams {
  name: string
  manufacturer: string
  znom_ohm: number
  pe_w: number
  citations: Record<string, number>
  notes: string
  not_a_datasheet: boolean
}

export interface ChatMessage {
  role: 'user' | 'assistant'
  content: string
}

export interface Measurement {
  id: string
  driver_id: string
  kind: 'frd' | 'zma'
  name: string
  points: number
  has_phase: boolean
  driver?: string
}

export interface XoverElement {
  kind: 'resistor' | 'inductor' | 'capacitor'
  value_mh?: number
  value_uf?: number
  value_ohm?: number
}

export interface XoverStage {
  shunt: boolean
  elements: XoverElement[]
}

export interface XoverNetwork {
  stages: XoverStage[]
}

export type XoverWaySource =
  | { type: 'design'; design_id: string }
  | { type: 'measurement'; frd_id: string; zma_id: string }

export interface XoverWay {
  name: string
  source: XoverWaySource
  network: XoverNetwork
  inverted: boolean
  level_db: number
}

export interface XoverConfig {
  schema_version: 1
  ways: XoverWay[]
}

export interface Xover {
  id: string
  project_id: string
  name: string
  config: XoverConfig
  created_at: string
  updated_at: string
}

export interface XoverSimResult {
  freq_hz: number[]
  ways: { name: string; spl_db: number[] }[]
  summed_db: number[]
  nulled_db: number[]
  amp_load_ohm: number[]
  min_amp_load_ohm: number
  min_amp_load_at_hz: number
  null_depth_db: number
  warnings: string[]
}

export interface SimResult {
  summary: SimSummary
  warnings: string[]
  curves: SimCurves
}

export interface CompareItem extends SimResult {
  variation_id: string
  design_id: string
  label: string
}

export interface SimulateRequest {
  driver: DriverParams
  box: BoxSpec
  input_voltage?: number
  grid?: { min_hz?: number; max_hz?: number; points_per_octave?: number }
}
