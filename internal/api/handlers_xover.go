package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/raceordie690/speakeasy/internal/physics"
	"github.com/raceordie690/speakeasy/internal/store"
	"github.com/raceordie690/speakeasy/internal/xover"
)

const maxMeasurementBytes = 4 << 20

// --- measurements -------------------------------------------------------------

type measurementDTO struct {
	ID       string `json:"id"`
	DriverID string `json:"driver_id"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	Points   int    `json:"points"`
	HasPhase bool   `json:"has_phase"`
	Driver   string `json:"driver,omitempty"`
}

// handleUploadMeasurement stores an FRD (response) or ZMA (impedance) file
// against a driver: multipart field "file" + form field "kind".
func (d *Deps) handleUploadMeasurement(w http.ResponseWriter, r *http.Request) {
	driverID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	user := currentUser(r)
	// The driver must be visible to the uploader (seed or own).
	if _, err := d.Store.GetDriver(r.Context(), store.GetDriverParams{
		ID: driverID, OwnerID: uuid.NullUUID{UUID: user.ID, Valid: true},
	}); storeErr(w, err) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxMeasurementBytes)
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_upload", "expected a text file in the \"file\" field")
		return
	}
	defer file.Close()

	kind := strings.ToLower(r.FormValue("kind"))
	var freq, value, phase []float64
	switch kind {
	case "frd":
		c, err := xover.ParseFRD(file)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "validation", "FRD parse: "+err.Error())
			return
		}
		freq, value, phase = c.FreqHz, c.MagDB, c.PhaseDeg
	case "zma":
		c, err := xover.ParseZMA(file)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "validation", "ZMA parse: "+err.Error())
			return
		}
		freq, value, phase = c.FreqHz, c.Ohm, c.PhaseDeg
	default:
		writeError(w, http.StatusUnprocessableEntity, "validation", "kind must be \"frd\" or \"zma\"")
		return
	}

	freqJSON, _ := json.Marshal(freq)
	valueJSON, _ := json.Marshal(value)
	var phaseJSON []byte
	if len(phase) > 0 {
		phaseJSON, _ = json.Marshal(phase)
	}
	row, err := d.Store.CreateMeasurement(r.Context(), store.CreateMeasurementParams{
		OwnerID: user.ID, DriverID: driverID, Kind: kind,
		Name: header.Filename, FreqHz: freqJSON, Value: valueJSON, PhaseDeg: phaseJSON,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, measurementDTO{
		ID: row.ID.String(), DriverID: driverID.String(), Kind: kind,
		Name: header.Filename, Points: len(freq), HasPhase: len(phase) > 0,
	})
}

func (d *Deps) handleListMeasurements(w http.ResponseWriter, r *http.Request) {
	rows, err := d.Store.ListMeasurements(r.Context(), currentUser(r).ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	out := make([]measurementDTO, 0, len(rows))
	for _, row := range rows {
		var freq []float64
		json.Unmarshal(row.FreqHz, &freq)
		out = append(out, measurementDTO{
			ID: row.ID.String(), DriverID: row.DriverID.String(), Kind: row.Kind,
			Name: row.Name, Points: len(freq), HasPhase: len(row.PhaseDeg) > 0,
			Driver: strings.TrimSpace(row.DriverManufacturer + " " + row.DriverName),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) handleDeleteMeasurement(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	n, err := d.Store.DeleteMeasurement(r.Context(), store.DeleteMeasurementParams{
		ID: id, OwnerID: currentUser(r).ID,
	})
	if storeErr(w, err) {
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- crossover simulation ------------------------------------------------------

type waySourceReq struct {
	Type     string    `json:"type"` // "design" | "measurement"
	DesignID uuid.UUID `json:"design_id"`
	FrdID    uuid.UUID `json:"frd_id"`
	ZmaID    uuid.UUID `json:"zma_id"`
}

type wayReq struct {
	Name     string          `json:"name"`
	Source   waySourceReq    `json:"source"`
	Network  json.RawMessage `json:"network"`
	Inverted bool            `json:"inverted"`
	LevelDB  float64         `json:"level_db"`
}

// resolveWay turns a way request into simulation-ready curves.
func (d *Deps) resolveWay(r *http.Request, req wayReq, grid []float64) (xover.Way, error) {
	way := xover.Way{Name: req.Name, Inverted: req.Inverted, LevelDB: req.LevelDB}

	network := xover.Network{}
	if len(req.Network) > 0 {
		var err error
		network, err = xover.ParseNetwork(req.Network)
		if err != nil {
			return way, err
		}
	}
	way.Network = network

	user := currentUser(r)
	switch req.Source.Type {
	case "design":
		design, err := d.Store.GetDesign(r.Context(), store.GetDesignParams{ID: req.Source.DesignID, OwnerID: user.ID})
		if err != nil {
			return way, fmt.Errorf("design not found")
		}
		drv, err := d.Store.GetDriver(r.Context(), store.GetDriverParams{
			ID: design.DriverID, OwnerID: uuid.NullUUID{UUID: user.ID, Valid: true},
		})
		if err != nil {
			return way, fmt.Errorf("design driver not found")
		}
		phys, err := driverParamsFromStore(drv).toPhysics()
		if err != nil {
			return way, err
		}
		box, err := physics.ParseBoxSpec(design.Box)
		if err != nil {
			return way, err
		}
		res, err := physics.Simulate(phys, box, physics.Input{VoltageRMS: 2.83, FreqHz: grid})
		if err != nil {
			return way, err
		}
		way.SPL = xover.Curve{FreqHz: res.FreqHz, MagDB: res.SPLdB, PhaseDeg: res.SPLPhaseDeg}
		way.Z = xover.ImpCurve{FreqHz: res.FreqHz, Ohm: res.ImpedanceOhm, PhaseDeg: res.ImpedancePhaseDeg}
		return way, nil

	case "measurement":
		frd, err := d.Store.GetMeasurement(r.Context(), store.GetMeasurementParams{ID: req.Source.FrdID, OwnerID: user.ID})
		if err != nil || frd.Kind != "frd" {
			return way, fmt.Errorf("frd_id must reference one of your FRD measurements")
		}
		zma, err := d.Store.GetMeasurement(r.Context(), store.GetMeasurementParams{ID: req.Source.ZmaID, OwnerID: user.ID})
		if err != nil || zma.Kind != "zma" {
			return way, fmt.Errorf("zma_id must reference one of your ZMA measurements")
		}
		way.SPL = curveFromRow(frd.FreqHz, frd.Value, frd.PhaseDeg)
		z := curveFromRow(zma.FreqHz, zma.Value, zma.PhaseDeg)
		way.Z = xover.ImpCurve{FreqHz: z.FreqHz, Ohm: z.MagDB, PhaseDeg: z.PhaseDeg}
		return way, nil
	}
	return way, fmt.Errorf("source.type must be \"design\" or \"measurement\"")
}

func curveFromRow(freqJSON, valueJSON, phaseJSON []byte) xover.Curve {
	var c xover.Curve
	json.Unmarshal(freqJSON, &c.FreqHz)
	json.Unmarshal(valueJSON, &c.MagDB)
	if len(phaseJSON) > 0 {
		json.Unmarshal(phaseJSON, &c.PhaseDeg)
	}
	return c
}

func (d *Deps) handleXoverSimulate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Grid gridRequest `json:"grid"`
		Ways []wayReq    `json:"ways"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Grid.MinHz == 0 {
		req.Grid.MinHz = 20
	}
	if req.Grid.MaxHz == 0 {
		req.Grid.MaxHz = 20000
	}
	grid, ok := req.Grid.build(w)
	if !ok {
		return
	}
	if len(req.Ways) < 1 || len(req.Ways) > 4 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "1 to 4 ways supported")
		return
	}

	ways := make([]xover.Way, 0, len(req.Ways))
	for i, wr := range req.Ways {
		way, err := d.resolveWay(r, wr, grid)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "validation",
				fmt.Sprintf("way %d: %s", i+1, err))
			return
		}
		ways = append(ways, way)
	}

	res, err := xover.Simulate(ways, grid)
	if err != nil {
		writeValidation(w, err)
		return
	}

	type wayOut struct {
		Name  string    `json:"name"`
		SPLdB []float64 `json:"spl_db"`
	}
	out := struct {
		FreqHz         []float64 `json:"freq_hz"`
		Ways           []wayOut  `json:"ways"`
		SummedDB       []float64 `json:"summed_db"`
		NulledDB       []float64 `json:"nulled_db"`
		AmpLoadOhm     []float64 `json:"amp_load_ohm"`
		MinAmpLoadOhm  float64   `json:"min_amp_load_ohm"`
		MinAmpLoadAtHz float64   `json:"min_amp_load_at_hz"`
		NullDepthDB    float64   `json:"null_depth_db"`
		Warnings       []string  `json:"warnings"`
	}{
		FreqHz: res.FreqHz, SummedDB: res.SummedDB, NulledDB: res.NulledDB,
		AmpLoadOhm: res.AmpLoadOhm, MinAmpLoadOhm: res.MinAmpLoadOhm,
		MinAmpLoadAtHz: res.MinAmpLoadAtHz, NullDepthDB: res.NullDepthDB,
		Warnings: []string{},
	}
	for _, wr := range res.Ways {
		out.Ways = append(out.Ways, wayOut{Name: wr.Name, SPLdB: wr.SPLdB})
	}
	if res.MinAmpLoadOhm < 3 {
		out.Warnings = append(out.Warnings, fmt.Sprintf(
			"amp_load_low: impedance dips to %.1f Ω at %.0f Hz — hard on most amplifiers",
			res.MinAmpLoadOhm, res.MinAmpLoadAtHz))
	}
	writeJSON(w, http.StatusOK, out)
}

// handleXoverGenerate emits a textbook ladder in wire units.
func (d *Deps) handleXoverGenerate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind      string  `json:"kind"` // "lowpass" | "highpass"
		Alignment string  `json:"alignment"`
		Order     int     `json:"order"`
		FcHz      float64 `json:"fc_hz"`
		ROhm      float64 `json:"r_ohm"`
		SnapE     int     `json:"snap_e"` // 0, 12 or 24
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.FcHz < 20 || req.FcHz > 20000 || req.ROhm < 1 || req.ROhm > 32 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "need 20 <= fc_hz <= 20000 and 1 <= r_ohm <= 32")
		return
	}
	var n xover.Network
	var err error
	switch req.Kind {
	case "lowpass":
		n, err = xover.GenerateLowpass(xover.Alignment(req.Alignment), req.Order, req.FcHz, req.ROhm)
	case "highpass":
		n, err = xover.GenerateHighpass(xover.Alignment(req.Alignment), req.Order, req.FcHz, req.ROhm)
	default:
		writeError(w, http.StatusUnprocessableEntity, "validation", "kind must be lowpass or highpass")
		return
	}
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation", err.Error())
		return
	}
	if req.SnapE == 12 || req.SnapE == 24 {
		n = xover.SnapNetwork(n, req.SnapE)
	}
	writeJSON(w, http.StatusOK, map[string]any{"network": toWireNetwork(n)})
}

// toWireNetwork converts SI element values to the component units the
// frontend edits (mH, µF, Ω).
func toWireNetwork(n xover.Network) map[string]any {
	stages := make([]map[string]any, 0, len(n.Stages))
	for _, s := range n.Stages {
		els := make([]map[string]any, 0, len(s.Elements))
		for _, e := range s.Elements {
			el := map[string]any{"kind": string(e.Kind)}
			switch e.Kind {
			case xover.Inductor:
				el["value_mh"] = round3(e.Value * 1000)
			case xover.Capacitor:
				el["value_uf"] = round3(e.Value * 1e6)
			case xover.Resistor:
				el["value_ohm"] = round3(e.Value)
			}
			els = append(els, el)
		}
		stages = append(stages, map[string]any{"shunt": s.Shunt, "elements": els})
	}
	return map[string]any{"stages": stages}
}

func round3(v float64) float64 {
	return float64(int(v*1000+0.5)) / 1000
}
