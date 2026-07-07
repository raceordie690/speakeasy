package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/raceordie690/speakeasy/internal/physics"
	"github.com/raceordie690/speakeasy/internal/store"
)

type designRequest struct {
	Name     string          `json:"name"`
	DriverID uuid.UUID       `json:"driver_id"`
	Box      json.RawMessage `json:"box"`
}

// validateDesign checks the name, resolves the driver (must be visible to the
// user), and validates the box spec against it. Returns the driver row.
func (d *Deps) validateDesign(w http.ResponseWriter, r *http.Request, req *designRequest) (store.Driver, bool) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "design name is required (max 200 chars)")
		return store.Driver{}, false
	}
	drv, err := d.Store.GetDriver(r.Context(), store.GetDriverParams{
		ID: req.DriverID, OwnerID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true},
	})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation", "driver_id does not reference a visible driver")
		return store.Driver{}, false
	}
	phys, err := driverParamsFromStore(drv).toPhysics()
	if err != nil {
		writeValidation(w, err)
		return store.Driver{}, false
	}
	box, err := physics.ParseBoxSpec(req.Box)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation", err.Error())
		return store.Driver{}, false
	}
	if err := box.Validate(phys); err != nil {
		writeValidation(w, err)
		return store.Driver{}, false
	}
	return drv, true
}

func (d *Deps) handleListDesigns(w http.ResponseWriter, r *http.Request) {
	projectID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	rows, err := d.Store.ListDesigns(r.Context(), store.ListDesignsParams{
		ProjectID: projectID, OwnerID: currentUser(r).ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	out := make([]designDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDesignDTO(row))
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) handleCreateDesign(w http.ResponseWriter, r *http.Request) {
	projectID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req designRequest
	if !readJSON(w, r, &req) {
		return
	}
	if _, ok := d.validateDesign(w, r, &req); !ok {
		return
	}
	row, err := d.Store.CreateDesign(r.Context(), store.CreateDesignParams{
		ID: projectID, OwnerID: currentUser(r).ID,
		Name: req.Name, DriverID: req.DriverID, Box: req.Box,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, toDesignDTO(row))
}

func (d *Deps) handleGetDesign(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	row, err := d.Store.GetDesign(r.Context(), store.GetDesignParams{ID: id, OwnerID: currentUser(r).ID})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toDesignDTO(row))
}

func (d *Deps) handleUpdateDesign(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req designRequest
	if !readJSON(w, r, &req) {
		return
	}
	if _, ok := d.validateDesign(w, r, &req); !ok {
		return
	}
	row, err := d.Store.UpdateDesign(r.Context(), store.UpdateDesignParams{
		ID: id, OwnerID: currentUser(r).ID,
		Name: req.Name, DriverID: req.DriverID, Box: req.Box,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toDesignDTO(row))
}

func (d *Deps) handleDeleteDesign(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	n, err := d.Store.DeleteDesign(r.Context(), store.DeleteDesignParams{ID: id, OwnerID: currentUser(r).ID})
	if storeErr(w, err) {
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleCreateVariation snapshots the design's current driver parameters and
// box spec into an immutable variation.
func (d *Deps) handleCreateVariation(w http.ResponseWriter, r *http.Request) {
	designID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Label                  string     `json:"label"`
		Notes                  string     `json:"notes"`
		CreatedFromVariationID *uuid.UUID `json:"created_from_variation_id"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Label = strings.TrimSpace(req.Label)
	if req.Label == "" || len(req.Label) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "variation label is required (max 200 chars)")
		return
	}

	user := currentUser(r)
	design, err := d.Store.GetDesign(r.Context(), store.GetDesignParams{ID: designID, OwnerID: user.ID})
	if storeErr(w, err) {
		return
	}
	drv, err := d.Store.GetDriver(r.Context(), store.GetDriverParams{
		ID: design.DriverID, OwnerID: uuid.NullUUID{UUID: user.ID, Valid: true},
	})
	if storeErr(w, err) {
		return
	}

	// The snapshot freezes the exact physics inputs: driver params by value
	// (later edits to the driver row must not change this variation) + box.
	snap := struct {
		Name         string `json:"name"`
		Manufacturer string `json:"manufacturer"`
		driverParams
	}{drv.Name, drv.Manufacturer, driverParamsFromStore(drv)}
	driverSnapshot, err := json.Marshal(snap)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}

	createdFrom := uuid.NullUUID{}
	if req.CreatedFromVariationID != nil {
		createdFrom = uuid.NullUUID{UUID: *req.CreatedFromVariationID, Valid: true}
	}
	row, err := d.Store.CreateVariation(r.Context(), store.CreateVariationParams{
		ID: designID, OwnerID: user.ID, Label: req.Label, Notes: req.Notes,
		DriverSnapshot: driverSnapshot, BoxSnapshot: design.Box,
		CreatedFromVariationID: createdFrom,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, toVariationDTO(row))
}

func (d *Deps) handleListVariations(w http.ResponseWriter, r *http.Request) {
	designID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	rows, err := d.Store.ListVariations(r.Context(), store.ListVariationsParams{
		DesignID: designID, OwnerID: currentUser(r).ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	out := make([]variationDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toVariationDTO(row))
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) handleUpdateVariation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Label string `json:"label"`
		Notes string `json:"notes"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Label = strings.TrimSpace(req.Label)
	if req.Label == "" || len(req.Label) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "variation label is required (max 200 chars)")
		return
	}
	row, err := d.Store.UpdateVariationMeta(r.Context(), store.UpdateVariationMetaParams{
		ID: id, OwnerID: currentUser(r).ID, Label: req.Label, Notes: req.Notes,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toVariationDTO(row))
}

func (d *Deps) handleDeleteVariation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	n, err := d.Store.DeleteVariation(r.Context(), store.DeleteVariationParams{ID: id, OwnerID: currentUser(r).ID})
	if storeErr(w, err) {
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleRestoreVariation copies a variation's box snapshot back into the
// working design (branch-like exploration without mutating the snapshot).
func (d *Deps) handleRestoreVariation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	user := currentUser(r)
	variation, err := d.Store.GetVariation(r.Context(), store.GetVariationParams{ID: id, OwnerID: user.ID})
	if storeErr(w, err) {
		return
	}
	design, err := d.Store.GetDesign(r.Context(), store.GetDesignParams{ID: variation.DesignID, OwnerID: user.ID})
	if storeErr(w, err) {
		return
	}
	updated, err := d.Store.UpdateDesign(r.Context(), store.UpdateDesignParams{
		ID: design.ID, OwnerID: user.ID,
		Name: design.Name, DriverID: design.DriverID, Box: variation.BoxSnapshot,
	})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toDesignDTO(updated))
}

// handleFinalizeDesign marks one of the design's variations as the chosen one
// (or clears the choice with a null variation_id).
func (d *Deps) handleFinalizeDesign(w http.ResponseWriter, r *http.Request) {
	designID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		VariationID *uuid.UUID `json:"variation_id"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	user := currentUser(r)
	final := uuid.NullUUID{}
	if req.VariationID != nil {
		variation, err := d.Store.GetVariation(r.Context(), store.GetVariationParams{ID: *req.VariationID, OwnerID: user.ID})
		if err != nil || variation.DesignID != designID {
			writeError(w, http.StatusUnprocessableEntity, "validation", "variation_id does not belong to this design")
			return
		}
		final = uuid.NullUUID{UUID: *req.VariationID, Valid: true}
	}
	n, err := d.Store.SetFinalVariation(r.Context(), store.SetFinalVariationParams{
		ID: designID, OwnerID: user.ID, FinalVariationID: final,
	})
	if storeErr(w, err) {
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	design, err := d.Store.GetDesign(r.Context(), store.GetDesignParams{ID: designID, OwnerID: user.ID})
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, toDesignDTO(design))
}
