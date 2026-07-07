package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

// uploadMeasurement posts a text measurement file and returns its id.
func uploadMeasurement(t *testing.T, c *http.Client, base, driverID, kind, content string) string {
	t.Helper()
	buf := &bytes.Buffer{}
	mw := multipart.NewWriter(buf)
	mw.WriteField("kind", kind)
	fw, _ := mw.CreateFormFile("file", "measure."+kind)
	fw.Write([]byte(content))
	mw.Close()
	req, _ := http.NewRequest("POST", base+"/api/v1/drivers/"+driverID+"/measurements", buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("upload %s: %d", kind, resp.StatusCode)
	}
	var out measurementDTO
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out.ID
}

// flatFRD/flatZMA build ideal flat measurement files.
func flatFRD(levelDB float64) string {
	var b strings.Builder
	b.WriteString("* fake measurement\n")
	for f := 20.0; f <= 40000; f *= 1.3 {
		fmt.Fprintf(&b, "%.1f %.1f 0.0\n", f, levelDB)
	}
	return b.String()
}

func flatZMA(ohm float64) string {
	var b strings.Builder
	for f := 20.0; f <= 40000; f *= 1.3 {
		fmt.Fprintf(&b, "%.1f %.2f 0.0\n", f, ohm)
	}
	return b.String()
}

func TestXoverMeasurementsAndSimulate(t *testing.T) {
	srv := newTestServer(t)
	alice := register(t, srv, "alice@example.com")

	var drivers []m
	doJSON(t, alice, "GET", srv.URL+"/api/v1/drivers?q=RS180", nil, &drivers)
	driverID := drivers[0]["id"].(string)

	frdID := uploadMeasurement(t, alice, srv.URL, driverID, "frd", flatFRD(90))
	zmaID := uploadMeasurement(t, alice, srv.URL, driverID, "zma", flatZMA(8))

	var list []m
	doJSON(t, alice, "GET", srv.URL+"/api/v1/measurements", nil, &list)
	if len(list) != 2 {
		t.Fatalf("measurements listed: %d, want 2", len(list))
	}

	// Generate LR4 low/high pass networks at 2 kHz into 8 Ω.
	var lp, hp struct {
		Network m `json:"network"`
	}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/xover/generate", m{
		"kind": "lowpass", "alignment": "lr", "order": 4, "fc_hz": 2000, "r_ohm": 8,
	}, &lp); s != 200 {
		t.Fatalf("generate lp: %d", s)
	}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/xover/generate", m{
		"kind": "highpass", "alignment": "lr", "order": 4, "fc_hz": 2000, "r_ohm": 8,
	}, &hp); s != 200 {
		t.Fatalf("generate hp: %d", s)
	}

	// Simulate a 2-way with both ways using the same flat measurements:
	// LR4 must sum flat at 90 dB with a deep reverse null.
	var res struct {
		FreqHz      []float64 `json:"freq_hz"`
		SummedDB    []float64 `json:"summed_db"`
		NullDepthDB float64   `json:"null_depth_db"`
		Ways        []struct {
			Name  string    `json:"name"`
			SPLdB []float64 `json:"spl_db"`
		} `json:"ways"`
		MinAmpLoadOhm float64  `json:"min_amp_load_ohm"`
		Warnings      []string `json:"warnings"`
	}
	source := m{"type": "measurement", "frd_id": frdID, "zma_id": zmaID}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/xover/simulate", m{
		"grid": m{"min_hz": 200, "max_hz": 20000, "points_per_octave": 24},
		"ways": []m{
			{"name": "Woofer", "source": source, "network": lp.Network},
			{"name": "Tweeter", "source": source, "network": hp.Network},
		},
	}, &res); s != 200 {
		t.Fatalf("simulate: %d", s)
	}
	for i, f := range res.FreqHz {
		if math.Abs(res.SummedDB[i]-90) > 0.1 {
			t.Fatalf("LR4 sum at %.0f Hz = %.2f dB, want 90 ±0.1", f, res.SummedDB[i])
		}
	}
	if res.NullDepthDB < 30 {
		t.Errorf("null depth %.1f dB, want ≥ 30", res.NullDepthDB)
	}
	if len(res.Ways) != 2 || res.Ways[0].Name != "Woofer" {
		t.Errorf("ways: %+v", res.Ways)
	}

	// Design-sourced way (uses the box simulator for SPL+Z).
	var proj, design m
	doJSON(t, alice, "POST", srv.URL+"/api/v1/projects", m{"name": "p"}, &proj)
	doJSON(t, alice, "POST", srv.URL+"/api/v1/projects/"+proj["id"].(string)+"/designs", m{
		"name": "woofer box", "driver_id": driverID,
		"box": m{"type": "sealed", "schema_version": 1, "vb_l": 20},
	}, &design)
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/xover/simulate", m{
		"ways": []m{
			{"name": "Woofer", "source": m{"type": "design", "design_id": design["id"]},
				"network": lp.Network},
		},
	}, &res); s != 200 {
		t.Fatalf("design-sourced simulate: %d", s)
	}

	// Crossover CRUD round-trip.
	var xo m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/projects/"+proj["id"].(string)+"/xovers", m{
		"name": "two-way", "config": m{"schema_version": 1, "ways": []m{}},
	}, &xo); s != 201 {
		t.Fatalf("create xover: %d", s)
	}
	if s := doJSON(t, alice, "PATCH", srv.URL+"/api/v1/xovers/"+xo["id"].(string), m{
		"name": "two-way v2", "config": m{"schema_version": 1, "fc": 2000},
	}, &xo); s != 200 || xo["name"] != "two-way v2" {
		t.Fatalf("update xover: %d %v", s, xo["name"])
	}

	// Ownership: bob sees nothing.
	bob := register(t, srv, "bob@example.com")
	if s := doJSON(t, bob, "GET", srv.URL+"/api/v1/xovers/"+xo["id"].(string), nil, nil); s != 404 {
		t.Errorf("bob GET xover: %d, want 404", s)
	}
	if s := doJSON(t, bob, "POST", srv.URL+"/api/v1/xover/simulate", m{
		"ways": []m{{"name": "W", "source": source, "network": lp.Network}},
	}, nil); s != 422 {
		t.Errorf("bob simulate with alice's measurements: %d, want 422", s)
	}
}
