package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/raceordie690/speakeasy/internal/store"
)

type driverRequest struct {
	Name         string `json:"name"`
	Manufacturer string `json:"manufacturer"`
	driverParams
	ZnomOhm *float64        `json:"znom_ohm"`
	PeW     *float64        `json:"pe_w"`
	Extra   json.RawMessage `json:"extra"`
}

func (req *driverRequest) validate(w http.ResponseWriter) bool {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "driver name is required (max 200 chars)")
		return false
	}
	// The physics validator is the source of truth for parameter sanity.
	if _, err := req.driverParams.toPhysics(); err != nil {
		writeValidation(w, err)
		return false
	}
	if len(req.Extra) == 0 {
		req.Extra = json.RawMessage(`{}`)
	}
	return true
}

func optFloat(p *float64) pgtype.Float8 {
	if p == nil {
		return pgtype.Float8{}
	}
	return pgtype.Float8{Float64: *p, Valid: true}
}

func (d *Deps) handleListDrivers(w http.ResponseWriter, r *http.Request) {
	rows, err := d.Store.ListDrivers(r.Context(), store.ListDriversParams{
		OwnerID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true},
		Query:   r.URL.Query().Get("q"),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	out := make([]driverDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDriverDTO(row))
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) handleGetDriver(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	row, err := d.Store.GetDriver(r.Context(), store.GetDriverParams{
		ID: id, OwnerID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true},
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toDriverDTO(row))
}

func (d *Deps) handleCreateDriver(w http.ResponseWriter, r *http.Request) {
	var req driverRequest
	if !readJSON(w, r, &req) || !req.validate(w) {
		return
	}
	row, err := d.Store.CreateDriver(r.Context(), store.CreateDriverParams{
		OwnerID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true},
		Name:    req.Name, Manufacturer: strings.TrimSpace(req.Manufacturer),
		FsHz: req.FsHz, Qes: req.Qes, Qms: req.Qms, VasL: req.VasL,
		ReOhm: req.ReOhm, LeMh: req.LeMh, SdCm2: req.SdCm2, XmaxMm: req.XmaxMm,
		ZnomOhm: optFloat(req.ZnomOhm), PeW: optFloat(req.PeW), Extra: req.Extra,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, toDriverDTO(row))
}

func (d *Deps) handleUpdateDriver(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req driverRequest
	if !readJSON(w, r, &req) || !req.validate(w) {
		return
	}
	row, err := d.Store.UpdateDriver(r.Context(), store.UpdateDriverParams{
		ID: id, OwnerID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true},
		Name: req.Name, Manufacturer: strings.TrimSpace(req.Manufacturer),
		FsHz: req.FsHz, Qes: req.Qes, Qms: req.Qms, VasL: req.VasL,
		ReOhm: req.ReOhm, LeMh: req.LeMh, SdCm2: req.SdCm2, XmaxMm: req.XmaxMm,
		ZnomOhm: optFloat(req.ZnomOhm), PeW: optFloat(req.PeW), Extra: req.Extra,
	})
	if storeErr(w, err) {
		// Seed drivers are not owned rows, so updates land here as not-found.
		return
	}
	writeJSON(w, http.StatusOK, toDriverDTO(row))
}

func (d *Deps) handleDeleteDriver(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	n, err := d.Store.DeleteDriver(r.Context(), store.DeleteDriverParams{
		ID: id, OwnerID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true},
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			writeError(w, http.StatusConflict, "in_use", "driver is used by one or more designs")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
