package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/raceordie690/speakeasy/internal/store"
)

type xoverDTO struct {
	ID        string          `json:"id"`
	ProjectID string          `json:"project_id"`
	Name      string          `json:"name"`
	Config    json.RawMessage `json:"config"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

func toXoverDTO(x store.Xover) xoverDTO {
	return xoverDTO{
		ID: x.ID.String(), ProjectID: x.ProjectID.String(), Name: x.Name,
		Config: json.RawMessage(x.Config), CreatedAt: ts(x.CreatedAt), UpdatedAt: ts(x.UpdatedAt),
	}
}

type xoverRequest struct {
	Name   string          `json:"name"`
	Config json.RawMessage `json:"config"`
}

func (req *xoverRequest) validate(w http.ResponseWriter) bool {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "crossover name is required (max 200 chars)")
		return false
	}
	if len(req.Config) == 0 {
		req.Config = json.RawMessage(`{}`)
	}
	return true
}

func (d *Deps) handleListXovers(w http.ResponseWriter, r *http.Request) {
	projectID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	rows, err := d.Store.ListXovers(r.Context(), store.ListXoversParams{
		ProjectID: projectID, OwnerID: currentUser(r).ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	out := make([]xoverDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toXoverDTO(row))
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) handleCreateXover(w http.ResponseWriter, r *http.Request) {
	projectID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req xoverRequest
	if !readJSON(w, r, &req) || !req.validate(w) {
		return
	}
	row, err := d.Store.CreateXover(r.Context(), store.CreateXoverParams{
		ID: projectID, OwnerID: currentUser(r).ID, Name: req.Name, Config: req.Config,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, toXoverDTO(row))
}

func (d *Deps) handleGetXover(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	row, err := d.Store.GetXover(r.Context(), store.GetXoverParams{ID: id, OwnerID: currentUser(r).ID})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toXoverDTO(row))
}

func (d *Deps) handleUpdateXover(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req xoverRequest
	if !readJSON(w, r, &req) || !req.validate(w) {
		return
	}
	row, err := d.Store.UpdateXover(r.Context(), store.UpdateXoverParams{
		ID: id, OwnerID: currentUser(r).ID, Name: req.Name, Config: req.Config,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toXoverDTO(row))
}

func (d *Deps) handleDeleteXover(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	n, err := d.Store.DeleteXover(r.Context(), store.DeleteXoverParams{ID: id, OwnerID: currentUser(r).ID})
	if storeErr(w, err) {
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
