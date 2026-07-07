package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/raceordie690/speakeasy/internal/physics"
	"github.com/raceordie690/speakeasy/internal/store"
)

// Port air velocity above this reads as audible chuffing risk.
const portVelocityWarnMS = 17.0

type gridRequest struct {
	MinHz           float64 `json:"min_hz"`
	MaxHz           float64 `json:"max_hz"`
	PointsPerOctave int     `json:"points_per_octave"`
}

func (g *gridRequest) build(w http.ResponseWriter) ([]float64, bool) {
	if g.MinHz == 0 {
		g.MinHz = 10
	}
	if g.MaxHz == 0 {
		g.MaxHz = 2000
	}
	if g.PointsPerOctave == 0 {
		g.PointsPerOctave = 48
	}
	if g.MinHz < 1 || g.MaxHz > 40000 || g.MaxHz <= g.MinHz || g.PointsPerOctave > 192 {
		writeError(w, http.StatusUnprocessableEntity, "validation",
			"grid must satisfy 1 <= min_hz < max_hz <= 40000 and points_per_octave <= 192")
		return nil, false
	}
	grid, err := physics.LogSpace(g.MinHz, g.MaxHz, g.PointsPerOctave)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation", err.Error())
		return nil, false
	}
	return grid, true
}

type simCurves struct {
	FreqHz             []float64 `json:"freq_hz"`
	SPLdB              []float64 `json:"spl_db"`
	ImpedanceOhm       []float64 `json:"impedance_ohm"`
	ImpedancePhaseDeg  []float64 `json:"impedance_phase_deg"`
	ExcursionMM        []float64 `json:"excursion_mm"`
	PortVelocityMS     []float64 `json:"port_velocity_ms,omitempty"`
	TerminusVelocityMS []float64 `json:"terminus_velocity_ms,omitempty"`
	GroupDelayMS       []float64 `json:"group_delay_ms"`
}

type simResult struct {
	Summary  physics.Summary `json:"summary"`
	Warnings []string        `json:"warnings"`
	Curves   simCurves       `json:"curves"`
}

// runSimulation validates, simulates, and packages one driver+box pair.
func runSimulation(w http.ResponseWriter, params driverParams, boxRaw json.RawMessage, voltage float64, grid []float64) (simResult, bool) {
	drv, err := params.toPhysics()
	if err != nil {
		writeValidation(w, err)
		return simResult{}, false
	}
	box, err := physics.ParseBoxSpec(boxRaw)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation", err.Error())
		return simResult{}, false
	}
	if voltage <= 0 || voltage > 200 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "input_voltage must be in (0, 200]")
		return simResult{}, false
	}
	res, err := physics.Simulate(drv, box, physics.Input{VoltageRMS: voltage, FreqHz: grid})
	if err != nil {
		writeValidation(w, err)
		return simResult{}, false
	}
	summary := physics.Summarize(drv, box, physics.Input{VoltageRMS: voltage}, res)

	out := simResult{
		Summary:  summary,
		Warnings: []string{},
		Curves: simCurves{
			FreqHz:            res.FreqHz,
			SPLdB:             res.SPLdB,
			ImpedanceOhm:      res.ImpedanceOhm,
			ImpedancePhaseDeg: res.ImpedancePhaseDeg,
			ExcursionMM:       scale(res.ExcursionM, 1000),
			GroupDelayMS:      scale(res.GroupDelayS, 1000),
		},
	}
	for _, rad := range res.Radiators {
		switch rad.Name {
		case "port":
			out.Curves.PortVelocityMS = rad.VelocityMS
		case "terminus":
			out.Curves.TerminusVelocityMS = rad.VelocityMS
		}
	}

	if summary.ExcursionOverXmax {
		out.Warnings = append(out.Warnings,
			fmt.Sprintf("excursion_over_xmax: peak cone excursion %.1f mm exceeds Xmax at %.2g V", summary.PeakExcursionMM, voltage))
	}
	if summary.PeakPortVelocity != nil && *summary.PeakPortVelocity > portVelocityWarnMS {
		out.Warnings = append(out.Warnings,
			fmt.Sprintf("port_velocity_high: %.1f m/s peak port air velocity (audible chuffing risk above %.0f m/s)", *summary.PeakPortVelocity, portVelocityWarnMS))
	}
	if summary.PortLengthMM != nil && *summary.PortLengthMM <= 0 {
		out.Warnings = append(out.Warnings,
			"port_unbuildable: this tuning needs a negative port length; use a smaller diameter, fewer ports, or a lower Fb")
	}
	return out, true
}

func scale(xs []float64, k float64) []float64 {
	out := make([]float64, len(xs))
	for i, x := range xs {
		out[i] = x * k
	}
	return out
}

func (d *Deps) handleSimulate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Driver       driverParams    `json:"driver"`
		Box          json.RawMessage `json:"box"`
		InputVoltage float64         `json:"input_voltage"`
		Grid         gridRequest     `json:"grid"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.InputVoltage == 0 {
		req.InputVoltage = 2.83
	}
	grid, ok := req.Grid.build(w)
	if !ok {
		return
	}
	result, ok := runSimulation(w, req.Driver, req.Box, req.InputVoltage, grid)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type compareItem struct {
	VariationID string `json:"variation_id"`
	DesignID    string `json:"design_id"`
	Label       string `json:"label"`
	simResult
}

// handleCompare simulates a set of saved variation snapshots on a shared grid.
func (d *Deps) handleCompare(w http.ResponseWriter, r *http.Request) {
	var req struct {
		VariationIDs []uuid.UUID `json:"variation_ids"`
		InputVoltage float64     `json:"input_voltage"`
		Grid         gridRequest `json:"grid"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if len(req.VariationIDs) < 1 || len(req.VariationIDs) > 8 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "variation_ids must contain 1 to 8 ids")
		return
	}
	if req.InputVoltage == 0 {
		req.InputVoltage = 2.83
	}
	grid, ok := req.Grid.build(w)
	if !ok {
		return
	}

	rows, err := d.Store.GetVariations(r.Context(), store.GetVariationsParams{
		Ids: req.VariationIDs, OwnerID: currentUser(r).ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	byID := map[uuid.UUID]store.DesignVariation{}
	for _, v := range rows {
		byID[v.ID] = v
	}

	items := make([]compareItem, 0, len(req.VariationIDs))
	for _, id := range req.VariationIDs {
		v, found := byID[id]
		if !found {
			writeError(w, http.StatusUnprocessableEntity, "validation", "variation "+id.String()+" not found")
			return
		}
		var params driverParams
		if err := json.Unmarshal(v.DriverSnapshot, &params); err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "corrupt driver snapshot")
			return
		}
		result, ok := runSimulation(w, params, json.RawMessage(v.BoxSnapshot), req.InputVoltage, grid)
		if !ok {
			return
		}
		items = append(items, compareItem{
			VariationID: id.String(), DesignID: v.DesignID.String(), Label: v.Label, simResult: result,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
