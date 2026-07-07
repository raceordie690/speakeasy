package api

import (
	"encoding/json"
	"net/http"

	"github.com/raceordie690/speakeasy/internal/physics"
)

type suggestionDTO struct {
	Label   string          `json:"label"`
	Box     json.RawMessage `json:"box"`
	Summary physics.Summary `json:"summary"`
}

// boxSpecJSON serializes a concrete BoxModel back into the wire union.
func boxSpecJSON(b physics.BoxModel) (json.RawMessage, bool) {
	switch box := b.(type) {
	case physics.SealedBox:
		return jsonMust(map[string]any{
			"type": "sealed", "schema_version": 1, "vb_l": round1(box.VbM3 * 1000),
		}), true
	case physics.PortedBox:
		return jsonMust(map[string]any{
			"type": "ported", "schema_version": 1,
			"vb_l": round1(box.VbM3 * 1000), "fb_hz": round1(box.FbHz),
			"port": map[string]any{"diameter_mm": box.PortDiaM * 1000, "count": box.PortCount},
		}), true
	}
	return nil, false
}

func jsonMust(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

// handleSuggest recommends enclosure alignments for a driver.
func (d *Deps) handleSuggest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Driver  driverParams `json:"driver"`
		BoxType string       `json:"box_type"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	drv, err := req.Driver.toPhysics()
	if err != nil {
		writeValidation(w, err)
		return
	}

	var suggestions []physics.Suggestion
	switch req.BoxType {
	case "sealed":
		suggestions = physics.SuggestSealed(drv)
	case "ported":
		suggestions = physics.SuggestPorted(drv)
	default:
		writeError(w, http.StatusUnprocessableEntity, "validation",
			"box_type must be \"sealed\" or \"ported\" (no TL suggestions yet)")
		return
	}

	grid, _ := physics.LogSpace(10, 2000, 48)
	out := make([]suggestionDTO, 0, len(suggestions))
	for _, s := range suggestions {
		spec, ok := boxSpecJSON(s.Box)
		if !ok {
			continue
		}
		res, err := physics.Simulate(drv, s.Box, physics.Input{VoltageRMS: 2.83, FreqHz: grid})
		if err != nil {
			continue
		}
		out = append(out, suggestionDTO{
			Label:   s.Label,
			Box:     spec,
			Summary: physics.Summarize(drv, s.Box, physics.Input{VoltageRMS: 2.83}, res),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"suggestions": out})
}
