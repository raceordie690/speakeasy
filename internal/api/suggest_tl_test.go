package api

import (
	"math"
	"testing"
)

func TestSimulateTLThroughHTTP(t *testing.T) {
	srv := newTestServer(t)
	alice := register(t, srv, "alice@example.com")

	req := m{
		"driver": b4Request()["driver"],
		"box": m{
			"type": "tl", "schema_version": 1, "end": "open",
			"segments": []m{
				{"length_mm": 1000, "area_start_cm2": 400, "area_end_cm2": 250, "stuffing_rayls_per_m": 400},
				{"length_mm": 700, "area_cm2": 250, "stuffing_rayls_per_m": 200},
			},
		},
		"grid": m{"min_hz": 15, "max_hz": 1000, "points_per_octave": 48},
	}
	var resp struct {
		Summary struct {
			TLLengthMM      *float64 `json:"tl_length_mm"`
			TLQuarterWaveHz *float64 `json:"tl_quarter_wave_hz"`
			PeakTerminusVel *float64 `json:"peak_terminus_velocity_ms"`
		} `json:"summary"`
		Curves struct {
			FreqHz             []float64 `json:"freq_hz"`
			TerminusVelocityMS []float64 `json:"terminus_velocity_ms"`
			PortVelocityMS     []float64 `json:"port_velocity_ms"`
		} `json:"curves"`
	}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/simulate", req, &resp); s != 200 {
		t.Fatalf("tl simulate: %d", s)
	}
	if resp.Summary.TLLengthMM == nil || *resp.Summary.TLLengthMM != 1700 {
		t.Errorf("tl length = %v, want 1700", resp.Summary.TLLengthMM)
	}
	if resp.Summary.TLQuarterWaveHz == nil || math.Abs(*resp.Summary.TLQuarterWaveHz-345.0/(4*1.7)) > 0.1 {
		t.Errorf("quarter wave = %v", resp.Summary.TLQuarterWaveHz)
	}
	if len(resp.Curves.TerminusVelocityMS) != len(resp.Curves.FreqHz) {
		t.Error("terminus velocity curve missing")
	}
	if len(resp.Curves.PortVelocityMS) != 0 {
		t.Error("TL must not return a port velocity curve")
	}

	// Closed TL: no terminus radiator.
	req["box"] = m{
		"type": "tl", "schema_version": 1, "end": "closed",
		"segments": []m{{"length_mm": 500, "area_cm2": 400, "stuffing_rayls_per_m": 800}},
	}
	var closed struct {
		Curves struct {
			TerminusVelocityMS []float64 `json:"terminus_velocity_ms"`
		} `json:"curves"`
	}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/simulate", req, &closed); s != 200 {
		t.Fatalf("closed tl simulate: %d", s)
	}
	if len(closed.Curves.TerminusVelocityMS) != 0 {
		t.Error("closed TL must not radiate from a terminus")
	}
}

func TestSuggestEndpoint(t *testing.T) {
	srv := newTestServer(t)
	alice := register(t, srv, "alice@example.com")

	var resp struct {
		Suggestions []struct {
			Label   string `json:"label"`
			Box     m      `json:"box"`
			Summary struct {
				F3Hz float64 `json:"f3_hz"`
			} `json:"summary"`
		} `json:"suggestions"`
	}
	req := m{"driver": b4Request()["driver"], "box_type": "sealed"}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/suggest", req, &resp); s != 200 {
		t.Fatalf("suggest sealed: %d", s)
	}
	if len(resp.Suggestions) == 0 {
		t.Fatal("no sealed suggestions")
	}
	for _, s := range resp.Suggestions {
		if s.Box["type"] != "sealed" || s.Box["vb_l"].(float64) <= 0 {
			t.Errorf("bad suggestion box: %v", s.Box)
		}
		if s.Summary.F3Hz <= 0 {
			t.Errorf("suggestion %q missing summary", s.Label)
		}
	}

	req["box_type"] = "ported"
	resp.Suggestions = nil
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/suggest", req, &resp); s != 200 {
		t.Fatalf("suggest ported: %d", s)
	}
	if len(resp.Suggestions) == 0 {
		t.Fatal("no ported suggestions")
	}
	if resp.Suggestions[0].Box["fb_hz"].(float64) <= 0 {
		t.Errorf("ported suggestion missing fb: %v", resp.Suggestions[0].Box)
	}

	req["box_type"] = "tl"
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/suggest", req, nil); s != 422 {
		t.Errorf("tl suggest should 422 for now, got %d", s)
	}
}
