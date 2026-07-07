package api

import (
	"math"
	"testing"
)

// b4Request builds a lossless B4 alignment request (Qts≈0.3827, Fb=Fs,
// Vb=Vas/√2) whose F3 must equal Fs — the same reference the physics
// package proves analytically, here verified through the HTTP layer.
func b4Request() m {
	qms := 3.0
	qts := 1 / 2.6131259297527530
	qes := 1 / (1/qts - 1/qms)
	return m{
		"driver": m{
			"fs_hz": 30, "qes": qes, "qms": qms, "vas_l": 100,
			"re_ohm": 6, "sd_cm2": 200, "xmax_mm": 5,
		},
		"box": m{
			"type": "ported", "schema_version": 1,
			"vb_l": 100 / math.Sqrt2, "fb_hz": 30,
			"port": m{"diameter_mm": 75, "count": 1},
			"ql":   0, "qa": 0, // lossless, as the alignment tables assume
		},
		"grid": m{"min_hz": 5, "max_hz": 2000, "points_per_octave": 96},
	}
}

func TestSimulateB4ThroughHTTP(t *testing.T) {
	srv := newTestServer(t)
	alice := register(t, srv, "alice@example.com")

	var resp struct {
		Summary struct {
			FbHz         *float64 `json:"fb_hz"`
			DetectedFbHz *float64 `json:"detected_fb_hz"`
			F3Hz         float64  `json:"f3_hz"`
			RippleDB     float64  `json:"ripple_db"`
			PortLengthMM *float64 `json:"port_length_mm"`
		} `json:"summary"`
		Warnings []string `json:"warnings"`
		Curves   struct {
			FreqHz         []float64 `json:"freq_hz"`
			SPLdB          []float64 `json:"spl_db"`
			ImpedanceOhm   []float64 `json:"impedance_ohm"`
			ExcursionMM    []float64 `json:"excursion_mm"`
			PortVelocityMS []float64 `json:"port_velocity_ms"`
			GroupDelayMS   []float64 `json:"group_delay_ms"`
		} `json:"curves"`
	}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/simulate", b4Request(), &resp); s != 200 {
		t.Fatalf("simulate: %d", s)
	}

	if resp.Summary.FbHz == nil || *resp.Summary.FbHz != 30 {
		t.Errorf("fb = %v, want 30", resp.Summary.FbHz)
	}
	if math.Abs(resp.Summary.F3Hz-30)/30 > 0.005 {
		t.Errorf("F3 = %g, want 30 (B4 alignment)", resp.Summary.F3Hz)
	}
	if resp.Summary.RippleDB > 0.02 {
		t.Errorf("ripple = %g, want ~0", resp.Summary.RippleDB)
	}
	if resp.Summary.DetectedFbHz == nil || math.Abs(*resp.Summary.DetectedFbHz-30)/30 > 0.01 {
		t.Errorf("detected fb = %v, want ≈30", resp.Summary.DetectedFbHz)
	}
	if resp.Summary.PortLengthMM == nil || *resp.Summary.PortLengthMM <= 0 {
		t.Errorf("port length = %v, want positive", resp.Summary.PortLengthMM)
	}
	n := len(resp.Curves.FreqHz)
	if n == 0 {
		t.Fatal("no curves returned")
	}
	for name, curve := range map[string][]float64{
		"spl": resp.Curves.SPLdB, "impedance": resp.Curves.ImpedanceOhm,
		"excursion": resp.Curves.ExcursionMM, "port_velocity": resp.Curves.PortVelocityMS,
		"group_delay": resp.Curves.GroupDelayMS,
	} {
		if len(curve) != n {
			t.Errorf("curve %s length %d, want %d", name, len(curve), n)
		}
	}

	// Sealed request: no port velocity curve, Qtc in summary.
	var sealed struct {
		Summary struct {
			Qtc  *float64 `json:"qtc"`
			FcHz *float64 `json:"fc_hz"`
		} `json:"summary"`
		Curves struct {
			PortVelocityMS []float64 `json:"port_velocity_ms"`
		} `json:"curves"`
	}
	req := m{
		"driver": b4Request()["driver"],
		"box":    m{"type": "sealed", "schema_version": 1, "vb_l": 50},
	}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/simulate", req, &sealed); s != 200 {
		t.Fatalf("sealed simulate: %d", s)
	}
	if sealed.Summary.Qtc == nil || sealed.Summary.FcHz == nil {
		t.Error("sealed summary must include qtc and fc_hz")
	}
	if len(sealed.Curves.PortVelocityMS) != 0 {
		t.Error("sealed box must not return port velocity")
	}

	// Validation errors surface as 422 with fields.
	bad := m{"driver": m{"fs_hz": -1}, "box": m{"type": "sealed", "vb_l": 20}}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/simulate", bad, nil); s != 422 {
		t.Errorf("invalid driver: %d, want 422", s)
	}
	unknown := m{"driver": b4Request()["driver"], "box": m{"type": "isobaric"}}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/simulate", unknown, nil); s != 422 {
		t.Errorf("unknown box type: %d, want 422", s)
	}

	// Anonymous simulate rejected.
	if s := doJSON(t, testClient(t), "POST", srv.URL+"/api/v1/simulate", b4Request(), nil); s != 401 {
		t.Errorf("anonymous simulate: %d, want 401", s)
	}
}

func TestCompareEndpoint(t *testing.T) {
	srv := newTestServer(t)
	alice := register(t, srv, "alice@example.com")

	// Find a seed driver.
	var drivers []m
	doJSON(t, alice, "GET", srv.URL+"/api/v1/drivers?q=RS180", nil, &drivers)
	if len(drivers) != 1 {
		t.Fatalf("seed driver lookup: %d results", len(drivers))
	}
	driverID := drivers[0]["id"].(string)

	var proj m
	doJSON(t, alice, "POST", srv.URL+"/api/v1/projects", m{"name": "p"}, &proj)
	var design m
	doJSON(t, alice, "POST", srv.URL+"/api/v1/projects/"+proj["id"].(string)+"/designs", m{
		"name": "d", "driver_id": driverID,
		"box": m{"type": "sealed", "schema_version": 1, "vb_l": 30},
	}, &design)
	designID := design["id"].(string)

	var v1, v2 m
	doJSON(t, alice, "POST", srv.URL+"/api/v1/designs/"+designID+"/variations", m{"label": "Sealed 30L"}, &v1)
	doJSON(t, alice, "PATCH", srv.URL+"/api/v1/designs/"+designID, m{
		"name": "d", "driver_id": driverID,
		"box": m{"type": "ported", "schema_version": 1, "vb_l": 45, "fb_hz": 32,
			"port": m{"diameter_mm": 75, "count": 1}},
	}, nil)
	doJSON(t, alice, "POST", srv.URL+"/api/v1/designs/"+designID+"/variations", m{"label": "Ported 45L"}, &v2)

	var resp struct {
		Items []struct {
			VariationID string `json:"variation_id"`
			Label       string `json:"label"`
			Summary     struct {
				Qtc  *float64 `json:"qtc"`
				FbHz *float64 `json:"fb_hz"`
			} `json:"summary"`
			Curves struct {
				FreqHz []float64 `json:"freq_hz"`
				SPLdB  []float64 `json:"spl_db"`
			} `json:"curves"`
		} `json:"items"`
	}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/compare", m{
		"variation_ids": []string{v1["id"].(string), v2["id"].(string)},
	}, &resp); s != 200 {
		t.Fatalf("compare: %d", s)
	}
	if len(resp.Items) != 2 {
		t.Fatalf("compare items = %d, want 2", len(resp.Items))
	}
	if resp.Items[0].Label != "Sealed 30L" || resp.Items[1].Label != "Ported 45L" {
		t.Errorf("labels out of order: %q, %q", resp.Items[0].Label, resp.Items[1].Label)
	}
	if resp.Items[0].Summary.Qtc == nil {
		t.Error("sealed item missing qtc")
	}
	if resp.Items[1].Summary.FbHz == nil {
		t.Error("ported item missing fb_hz")
	}
	// Shared grid across items.
	if len(resp.Items[0].Curves.FreqHz) != len(resp.Items[1].Curves.FreqHz) {
		t.Error("compare items must share one grid")
	}

	// The sealed snapshot must simulate with its frozen params even though
	// the working design is now ported — that's the point of snapshots.
	if resp.Items[0].Summary.FbHz != nil {
		t.Error("sealed snapshot gained a tuning frequency; snapshot leaked")
	}

	// Bob can't compare alice's variations.
	bob := register(t, srv, "bob@example.com")
	if s := doJSON(t, bob, "POST", srv.URL+"/api/v1/compare", m{
		"variation_ids": []string{v1["id"].(string), v2["id"].(string)},
	}, nil); s != 422 {
		t.Errorf("bob compare: %d, want 422", s)
	}
}
