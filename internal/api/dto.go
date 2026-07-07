package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/raceordie690/speakeasy/internal/physics"
	"github.com/raceordie690/speakeasy/internal/store"
)

// pathUUID parses the {name} path segment as a UUID, writing a 404 on failure
// (malformed IDs can't exist, so not-found is the honest answer).
func pathUUID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return uuid.Nil, false
	}
	return id, true
}

func ts(t pgtype.Timestamptz) string { return t.Time.UTC().Format(time.RFC3339) }

// driverParams is the wire form of Thiele/Small parameters, in datasheet
// units (Hz, Ω, mH, L, cm², mm). It doubles as the immutable variation
// snapshot format.
type driverParams struct {
	FsHz   float64 `json:"fs_hz"`
	Qes    float64 `json:"qes"`
	Qms    float64 `json:"qms"`
	VasL   float64 `json:"vas_l"`
	ReOhm  float64 `json:"re_ohm"`
	LeMh   float64 `json:"le_mh"`
	SdCm2  float64 `json:"sd_cm2"`
	XmaxMm float64 `json:"xmax_mm"`
}

// toPhysics converts to SI and derives the electromechanical parameters.
func (p driverParams) toPhysics() (physics.Driver, error) {
	d := physics.Driver{
		FsHz:  p.FsHz,
		Qes:   p.Qes,
		Qms:   p.Qms,
		VasM3: p.VasL / 1000,
		ReOhm: p.ReOhm,
		LeH:   p.LeMh / 1000,
		SdM2:  p.SdCm2 / 1e4,
		XmaxM: p.XmaxMm / 1000,
	}
	if err := d.Complete(); err != nil {
		return physics.Driver{}, err
	}
	return d, nil
}

func driverParamsFromStore(row store.Driver) driverParams {
	return driverParams{
		FsHz: row.FsHz, Qes: row.Qes, Qms: row.Qms, VasL: row.VasL,
		ReOhm: row.ReOhm, LeMh: row.LeMh, SdCm2: row.SdCm2, XmaxMm: row.XmaxMm,
	}
}

type driverDTO struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	Name         string `json:"name"`
	Manufacturer string `json:"manufacturer"`
	driverParams
	ZnomOhm *float64        `json:"znom_ohm,omitempty"`
	PeW     *float64        `json:"pe_w,omitempty"`
	Extra   json.RawMessage `json:"extra,omitempty"`
}

func toDriverDTO(row store.Driver) driverDTO {
	dto := driverDTO{
		ID:           row.ID.String(),
		Source:       string(row.Source),
		Name:         row.Name,
		Manufacturer: row.Manufacturer,
		driverParams: driverParamsFromStore(row),
		Extra:        json.RawMessage(row.Extra),
	}
	if row.ZnomOhm.Valid {
		v := row.ZnomOhm.Float64
		dto.ZnomOhm = &v
	}
	if row.PeW.Valid {
		v := row.PeW.Float64
		dto.PeW = &v
	}
	return dto
}

type projectDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func toProjectDTO(p store.Project) projectDTO {
	return projectDTO{
		ID: p.ID.String(), Name: p.Name, Description: p.Description,
		CreatedAt: ts(p.CreatedAt), UpdatedAt: ts(p.UpdatedAt),
	}
}

type designDTO struct {
	ID               string          `json:"id"`
	ProjectID        string          `json:"project_id"`
	Name             string          `json:"name"`
	DriverID         string          `json:"driver_id"`
	Box              json.RawMessage `json:"box"`
	FinalVariationID *string         `json:"final_variation_id"`
	CreatedAt        string          `json:"created_at"`
	UpdatedAt        string          `json:"updated_at"`
}

func toDesignDTO(d store.Design) designDTO {
	dto := designDTO{
		ID: d.ID.String(), ProjectID: d.ProjectID.String(), Name: d.Name,
		DriverID: d.DriverID.String(), Box: json.RawMessage(d.Box),
		CreatedAt: ts(d.CreatedAt), UpdatedAt: ts(d.UpdatedAt),
	}
	if d.FinalVariationID.Valid {
		v := d.FinalVariationID.UUID.String()
		dto.FinalVariationID = &v
	}
	return dto
}

type variationDTO struct {
	ID                     string          `json:"id"`
	DesignID               string          `json:"design_id"`
	Label                  string          `json:"label"`
	Notes                  string          `json:"notes"`
	DriverSnapshot         json.RawMessage `json:"driver_snapshot"`
	BoxSnapshot            json.RawMessage `json:"box_snapshot"`
	CreatedFromVariationID *string         `json:"created_from_variation_id"`
	CreatedAt              string          `json:"created_at"`
}

func toVariationDTO(v store.DesignVariation) variationDTO {
	dto := variationDTO{
		ID: v.ID.String(), DesignID: v.DesignID.String(), Label: v.Label, Notes: v.Notes,
		DriverSnapshot: json.RawMessage(v.DriverSnapshot), BoxSnapshot: json.RawMessage(v.BoxSnapshot),
		CreatedAt: ts(v.CreatedAt),
	}
	if v.CreatedFromVariationID.Valid {
		s := v.CreatedFromVariationID.UUID.String()
		dto.CreatedFromVariationID = &s
	}
	return dto
}

type comparisonDTO struct {
	ID           string   `json:"id"`
	ProjectID    string   `json:"project_id"`
	Name         string   `json:"name"`
	VariationIDs []string `json:"variation_ids"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}
