package api

import (
	"fmt"
	"testing"
)

type m = map[string]any

func TestProjectDesignVariationFlow(t *testing.T) {
	srv := newTestServer(t)
	alice := register(t, srv, "alice@example.com")

	// Seed drivers are visible.
	var drivers []m
	if s := doJSON(t, alice, "GET", srv.URL+"/api/v1/drivers", nil, &drivers); s != 200 {
		t.Fatalf("list drivers: %d", s)
	}
	if len(drivers) < 5 {
		t.Fatalf("expected seed drivers, got %d", len(drivers))
	}
	var driverID string
	for _, d := range drivers {
		if d["name"] == "RS180-8" {
			driverID = d["id"].(string)
		}
	}
	if driverID == "" {
		t.Fatal("seed driver RS180-8 not found")
	}

	// Search filter.
	var filtered []m
	doJSON(t, alice, "GET", srv.URL+"/api/v1/drivers?q=scan", nil, &filtered)
	if len(filtered) != 2 {
		t.Errorf("driver search 'scan': got %d results, want 2", len(filtered))
	}

	// Project CRUD.
	var proj m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/projects", m{"name": "Bookshelf build"}, &proj); s != 201 {
		t.Fatalf("create project: %d", s)
	}
	projID := proj["id"].(string)

	// Create a sealed design; invalid box must 422.
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/projects/"+projID+"/designs", m{
		"name": "bad", "driver_id": driverID,
		"box": m{"type": "sealed", "schema_version": 1, "vb_l": -5},
	}, nil); s != 422 {
		t.Errorf("negative volume: %d, want 422", s)
	}
	var design m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/projects/"+projID+"/designs", m{
		"name": "Sealed 20L", "driver_id": driverID,
		"box": m{"type": "sealed", "schema_version": 1, "vb_l": 20},
	}, &design); s != 201 {
		t.Fatalf("create design: %d %v", 0, design)
	}
	designID := design["id"].(string)

	// Snapshot a variation, then mutate the working design.
	var v1 m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/designs/"+designID+"/variations", m{
		"label": "Sealed 20L",
	}, &v1); s != 201 {
		t.Fatalf("create variation: %d", s)
	}
	if s := doJSON(t, alice, "PATCH", srv.URL+"/api/v1/designs/"+designID, m{
		"name": "Ported 45L", "driver_id": driverID,
		"box": m{"type": "ported", "schema_version": 1, "vb_l": 45, "fb_hz": 32,
			"port": m{"diameter_mm": 75, "count": 1}},
	}, nil); s != 200 {
		t.Fatalf("update design: %d", s)
	}
	var v2 m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/designs/"+designID+"/variations", m{
		"label": "Ported 45L @32Hz",
	}, &v2); s != 201 {
		t.Fatalf("create variation 2: %d", s)
	}

	// Immutability: v1's snapshot still holds the sealed box.
	var variations []m
	doJSON(t, alice, "GET", srv.URL+"/api/v1/designs/"+designID+"/variations", nil, &variations)
	if len(variations) != 2 {
		t.Fatalf("got %d variations, want 2", len(variations))
	}
	for _, v := range variations {
		box := v["box_snapshot"].(m)
		switch v["id"] {
		case v1["id"]:
			if box["type"] != "sealed" || box["vb_l"].(float64) != 20 {
				t.Errorf("v1 snapshot mutated: %v", box)
			}
			snap := v["driver_snapshot"].(m)
			if snap["fs_hz"].(float64) != 37.3 {
				t.Errorf("v1 driver snapshot fs = %v, want 37.3", snap["fs_hz"])
			}
		case v2["id"]:
			if box["type"] != "ported" {
				t.Errorf("v2 snapshot wrong: %v", box)
			}
		}
	}

	// Restore v1 back into the working design.
	var restored m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/variations/"+v1["id"].(string)+"/restore", nil, &restored); s != 200 {
		t.Fatalf("restore: %d", s)
	}
	if restored["box"].(m)["type"] != "sealed" {
		t.Errorf("restored box = %v, want sealed", restored["box"])
	}

	// Comparison over both variations.
	var comp m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/projects/"+projID+"/comparisons", m{
		"name":          "sealed vs ported",
		"variation_ids": []string{v1["id"].(string), v2["id"].(string)},
	}, &comp); s != 201 {
		t.Fatalf("create comparison: %d", s)
	}
	if got := len(comp["variation_ids"].([]any)); got != 2 {
		t.Errorf("comparison has %d variations, want 2", got)
	}

	// Finalize.
	var final m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/designs/"+designID+"/finalize", m{
		"variation_id": v2["id"],
	}, &final); s != 200 {
		t.Fatalf("finalize: %d", s)
	}
	if final["final_variation_id"] != v2["id"] {
		t.Errorf("final variation = %v, want %v", final["final_variation_id"], v2["id"])
	}

	// Ownership isolation: bob sees none of alice's data.
	bob := register(t, srv, "bob@example.com")
	var bobProjects []m
	doJSON(t, bob, "GET", srv.URL+"/api/v1/projects", nil, &bobProjects)
	if len(bobProjects) != 0 {
		t.Errorf("bob sees %d projects, want 0", len(bobProjects))
	}
	for path, want := range map[string]int{
		"/api/v1/projects/" + projID:                 404,
		"/api/v1/designs/" + designID:                404,
		"/api/v1/comparisons/" + comp["id"].(string): 404,
	} {
		if s := doJSON(t, bob, "GET", srv.URL+path, nil, nil); s != want {
			t.Errorf("bob GET %s: %d, want %d", path, s, want)
		}
	}
	if s := doJSON(t, bob, "POST", srv.URL+"/api/v1/designs/"+designID+"/variations", m{"label": "x"}, nil); s != 404 {
		t.Errorf("bob create variation on alice design: %d, want 404", s)
	}

	// Seed drivers can't be edited or deleted.
	if s := doJSON(t, alice, "PATCH", srv.URL+"/api/v1/drivers/"+driverID, m{
		"name": "hax", "fs_hz": 1, "qes": 1, "qms": 1, "vas_l": 1, "re_ohm": 1, "sd_cm2": 1,
	}, nil); s != 404 && s != 422 {
		t.Errorf("edit seed driver: %d, want 404/422", s)
	}
	if s := doJSON(t, alice, "DELETE", srv.URL+"/api/v1/drivers/"+driverID, nil, nil); s != 404 {
		t.Errorf("delete seed driver: %d, want 404", s)
	}
}

func TestUserDriverCRUD(t *testing.T) {
	srv := newTestServer(t)
	alice := register(t, srv, "alice@example.com")

	body := m{
		"name": "My Custom 8", "manufacturer": "Garage",
		"fs_hz": 29, "qes": 0.45, "qms": 3.1, "vas_l": 55,
		"re_ohm": 5.6, "le_mh": 0.9, "sd_cm2": 220, "xmax_mm": 7.5,
	}
	var drv m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/drivers", body, &drv); s != 201 {
		t.Fatalf("create driver: %d %v", s, drv)
	}
	id := drv["id"].(string)

	// Inconsistent parameters rejected with field errors.
	bad := m{"name": "bad", "fs_hz": -1, "qes": 0.4, "qms": 3, "vas_l": 20, "re_ohm": 6, "sd_cm2": 100}
	var errResp m
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/drivers", bad, &errResp); s != 422 {
		t.Errorf("invalid driver: %d, want 422", s)
	}

	// Other users can't see it.
	bob := register(t, srv, "bob@example.com")
	if s := doJSON(t, bob, "GET", srv.URL+"/api/v1/drivers/"+id, nil, nil); s != 404 {
		t.Errorf("bob GET alice driver: %d, want 404", s)
	}

	body["fs_hz"] = 28.0
	if s := doJSON(t, alice, "PATCH", srv.URL+"/api/v1/drivers/"+id, body, &drv); s != 200 {
		t.Fatalf("update driver: %d", s)
	}
	if drv["fs_hz"].(float64) != 28 {
		t.Errorf("fs after update = %v", drv["fs_hz"])
	}
	if s := doJSON(t, alice, "DELETE", srv.URL+"/api/v1/drivers/"+id, nil, nil); s != 204 {
		t.Errorf("delete driver: %d, want 204", s)
	}
}

func TestComparisonValidation(t *testing.T) {
	srv := newTestServer(t)
	alice := register(t, srv, "alice@example.com")
	var proj m
	doJSON(t, alice, "POST", srv.URL+"/api/v1/projects", m{"name": "p"}, &proj)
	projID := proj["id"].(string)

	// Fewer than 2 variations rejected.
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/projects/"+projID+"/comparisons", m{
		"name": "solo", "variation_ids": []string{"6ba7b810-9dad-11d1-80b4-00c04fd430c8"},
	}, nil); s != 422 {
		t.Errorf("1-variation comparison: %d, want 422", s)
	}
	// Unknown variation ids rejected.
	ids := make([]string, 2)
	for i := range ids {
		ids[i] = fmt.Sprintf("6ba7b810-9dad-11d1-80b4-00c04fd430c%d", i)
	}
	if s := doJSON(t, alice, "POST", srv.URL+"/api/v1/projects/"+projID+"/comparisons", m{
		"name": "ghosts", "variation_ids": ids,
	}, nil); s != 422 {
		t.Errorf("unknown variations: %d, want 422", s)
	}
}
