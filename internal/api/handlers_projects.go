package api

import (
	"net/http"
	"strings"

	"github.com/raceordie690/speakeasy/internal/store"
)

type projectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (p *projectRequest) validate(w http.ResponseWriter) bool {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || len(p.Name) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "project name is required (max 200 chars)")
		return false
	}
	return true
}

func (d *Deps) handleListProjects(w http.ResponseWriter, r *http.Request) {
	rows, err := d.Store.ListProjects(r.Context(), currentUser(r).ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	out := make([]projectDTO, 0, len(rows))
	for _, p := range rows {
		out = append(out, toProjectDTO(p))
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var req projectRequest
	if !readJSON(w, r, &req) || !req.validate(w) {
		return
	}
	p, err := d.Store.CreateProject(r.Context(), store.CreateProjectParams{
		OwnerID: currentUser(r).ID, Name: req.Name, Description: req.Description,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, toProjectDTO(p))
}

func (d *Deps) handleGetProject(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	p, err := d.Store.GetProject(r.Context(), store.GetProjectParams{ID: id, OwnerID: currentUser(r).ID})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toProjectDTO(p))
}

func (d *Deps) handleUpdateProject(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req projectRequest
	if !readJSON(w, r, &req) || !req.validate(w) {
		return
	}
	p, err := d.Store.UpdateProject(r.Context(), store.UpdateProjectParams{
		ID: id, OwnerID: currentUser(r).ID, Name: req.Name, Description: req.Description,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toProjectDTO(p))
}

func (d *Deps) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	n, err := d.Store.DeleteProject(r.Context(), store.DeleteProjectParams{ID: id, OwnerID: currentUser(r).ID})
	if storeErr(w, err) {
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
