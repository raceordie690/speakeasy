// Package seed embeds the bundled driver library and loads it at startup.
package seed

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/raceordie690/speakeasy/internal/store"
)

//go:embed drivers.json
var driversJSON []byte

// SeedDriver mirrors one entry of drivers.json.
type SeedDriver struct {
	Name         string  `json:"name"`
	Manufacturer string  `json:"manufacturer"`
	FsHz         float64 `json:"fs_hz"`
	Qes          float64 `json:"qes"`
	Qms          float64 `json:"qms"`
	VasL         float64 `json:"vas_l"`
	ReOhm        float64 `json:"re_ohm"`
	LeMh         float64 `json:"le_mh"`
	SdCm2        float64 `json:"sd_cm2"`
	XmaxMm       float64 `json:"xmax_mm"`
	ZnomOhm      float64 `json:"znom_ohm"`
	PeW          float64 `json:"pe_w"`
}

// Drivers returns the embedded seed library.
func Drivers() ([]SeedDriver, error) {
	var doc struct {
		Drivers []SeedDriver `json:"drivers"`
	}
	if err := json.Unmarshal(driversJSON, &doc); err != nil {
		return nil, fmt.Errorf("parse embedded drivers.json: %w", err)
	}
	return doc.Drivers, nil
}

// Apply upserts every seed driver (keyed by name among source='seed' rows).
func Apply(ctx context.Context, s *store.Store) error {
	drivers, err := Drivers()
	if err != nil {
		return err
	}
	for _, d := range drivers {
		err := s.UpsertSeedDriver(ctx, store.UpsertSeedDriverParams{
			Name:         d.Name,
			Manufacturer: d.Manufacturer,
			FsHz:         d.FsHz,
			Qes:          d.Qes,
			Qms:          d.Qms,
			VasL:         d.VasL,
			ReOhm:        d.ReOhm,
			LeMh:         d.LeMh,
			SdCm2:        d.SdCm2,
			XmaxMm:       d.XmaxMm,
			ZnomOhm:      pgtype.Float8{Float64: d.ZnomOhm, Valid: d.ZnomOhm > 0},
			PeW:          pgtype.Float8{Float64: d.PeW, Valid: d.PeW > 0},
			Extra:        []byte(`{}`),
		})
		if err != nil {
			return fmt.Errorf("seed driver %q: %w", d.Name, err)
		}
	}
	return nil
}
