package api

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/raceordie690/speakeasy/internal/store"
)

type comparisonRequest struct {
	Name         string      `json:"name"`
	VariationIDs []uuid.UUID `json:"variation_ids"`
}

func (req *comparisonRequest) validate(w http.ResponseWriter) bool {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "comparison name is required (max 200 chars)")
		return false
	}
	if len(req.VariationIDs) < 2 || len(req.VariationIDs) > 8 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "a comparison needs between 2 and 8 variations")
		return false
	}
	return true
}

// checkVariationsVisible verifies every id resolves to a variation the user owns.
func (d *Deps) checkVariationsVisible(w http.ResponseWriter, r *http.Request, ids []uuid.UUID) bool {
	rows, err := d.Store.GetVariations(r.Context(), store.GetVariationsParams{
		Ids: ids, OwnerID: currentUser(r).ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return false
	}
	found := map[uuid.UUID]bool{}
	for _, v := range rows {
		found[v.ID] = true
	}
	for _, id := range ids {
		if !found[id] {
			writeError(w, http.StatusUnprocessableEntity, "validation", "variation "+id.String()+" not found")
			return false
		}
	}
	return true
}

func (d *Deps) comparisonDTO(r *http.Request, c store.Comparison) (comparisonDTO, error) {
	ids, err := d.Store.ListComparisonVariationIDs(r.Context(), c.ID)
	if err != nil {
		return comparisonDTO{}, err
	}
	out := comparisonDTO{
		ID: c.ID.String(), ProjectID: c.ProjectID.String(), Name: c.Name,
		VariationIDs: make([]string, 0, len(ids)),
		CreatedAt:    ts(c.CreatedAt), UpdatedAt: ts(c.UpdatedAt),
	}
	for _, id := range ids {
		out.VariationIDs = append(out.VariationIDs, id.String())
	}
	return out, nil
}

func (d *Deps) setComparisonVariations(r *http.Request, comparisonID uuid.UUID, ids []uuid.UUID) error {
	if err := d.Store.ClearComparisonVariations(r.Context(), comparisonID); err != nil {
		return err
	}
	for i, id := range ids {
		err := d.Store.AddComparisonVariation(r.Context(), store.AddComparisonVariationParams{
			ComparisonID: comparisonID, VariationID: id, SortOrder: int32(i),
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (d *Deps) handleListComparisons(w http.ResponseWriter, r *http.Request) {
	projectID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	rows, err := d.Store.ListComparisons(r.Context(), store.ListComparisonsParams{
		ProjectID: projectID, OwnerID: currentUser(r).ID,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	out := make([]comparisonDTO, 0, len(rows))
	for _, c := range rows {
		dto, err := d.comparisonDTO(r, c)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		out = append(out, dto)
	}
	writeJSON(w, http.StatusOK, out)
}

func (d *Deps) handleCreateComparison(w http.ResponseWriter, r *http.Request) {
	projectID, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req comparisonRequest
	if !readJSON(w, r, &req) || !req.validate(w) || !d.checkVariationsVisible(w, r, req.VariationIDs) {
		return
	}
	c, err := d.Store.CreateComparison(r.Context(), store.CreateComparisonParams{
		ID: projectID, OwnerID: currentUser(r).ID, Name: req.Name,
	})
	if storeErr(w, err) {
		return
	}
	if err := d.setComparisonVariations(r, c.ID, req.VariationIDs); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	dto, err := d.comparisonDTO(r, c)
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, dto)
}

func (d *Deps) handleGetComparison(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	c, err := d.Store.GetComparison(r.Context(), store.GetComparisonParams{ID: id, OwnerID: currentUser(r).ID})
	if storeErr(w, err) {
		return
	}
	dto, err := d.comparisonDTO(r, c)
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, dto)
}

func (d *Deps) handleUpdateComparison(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	var req comparisonRequest
	if !readJSON(w, r, &req) || !req.validate(w) || !d.checkVariationsVisible(w, r, req.VariationIDs) {
		return
	}
	c, err := d.Store.RenameComparison(r.Context(), store.RenameComparisonParams{
		ID: id, OwnerID: currentUser(r).ID, Name: req.Name,
	})
	if storeErr(w, err) {
		return
	}
	if err := d.setComparisonVariations(r, c.ID, req.VariationIDs); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	dto, err := d.comparisonDTO(r, c)
	if storeErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, dto)
}

func (d *Deps) handleDeleteComparison(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	n, err := d.Store.DeleteComparison(r.Context(), store.DeleteComparisonParams{ID: id, OwnerID: currentUser(r).ID})
	if storeErr(w, err) {
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
