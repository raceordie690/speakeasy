package physics

import (
	"encoding/json"
	"fmt"
	"math"
)

// PortedBox is a bass-reflex enclosure parametrized by net volume and tuning
// frequency; the port geometry determines air velocity and physical length.
type PortedBox struct {
	VbM3      float64
	FbHz      float64
	PortDiaM  float64
	PortCount int
	// Ql models leakage losses (parallel), Qa absorption losses (series with
	// the box compliance), both referenced to Fb. <= 0 disables a term;
	// published alignments assume both disabled.
	Ql float64
	Qa float64
	// EndCorr is the total end-correction factor k in ΔL = k·a. Zero means
	// the default 1.46 (one flanged end at 0.85a + one free end at 0.61a).
	EndCorr float64
}

// End-correction factors by port mounting.
const (
	EndCorrOneFlanged  = 0.85 + 0.61 // flush in the baffle, free inner end (default)
	EndCorrBothFlanged = 0.85 + 0.85 // both ends flanged (e.g. external flares)
	EndCorrBothFree    = 0.61 + 0.61 // tube suspended away from walls
)

func init() {
	registerBox(KindPorted, func(raw json.RawMessage) (BoxModel, error) {
		var spec struct {
			VbL  float64 `json:"vb_l"`
			FbHz float64 `json:"fb_hz"`
			Port struct {
				DiameterMM float64 `json:"diameter_mm"`
				Count      int     `json:"count"`
			} `json:"port"`
			Ql            *float64 `json:"ql"`
			Qa            *float64 `json:"qa"`
			EndCorrection string   `json:"end_correction"`
		}
		if err := json.Unmarshal(raw, &spec); err != nil {
			return nil, fmt.Errorf("invalid ported box spec: %w", err)
		}
		b := PortedBox{
			VbM3:      spec.VbL / 1000,
			FbHz:      spec.FbHz,
			PortDiaM:  spec.Port.DiameterMM / 1000,
			PortCount: spec.Port.Count,
			Ql:        7, // sensible default for a real, reasonably sealed cabinet
		}
		if b.PortCount == 0 {
			b.PortCount = 1
		}
		if spec.Ql != nil {
			b.Ql = *spec.Ql
		}
		if spec.Qa != nil {
			b.Qa = *spec.Qa
		}
		switch spec.EndCorrection {
		case "", "one_flanged":
			b.EndCorr = EndCorrOneFlanged
		case "both_flanged":
			b.EndCorr = EndCorrBothFlanged
		case "both_free":
			b.EndCorr = EndCorrBothFree
		default:
			return nil, fmt.Errorf("unknown end_correction %q (one_flanged, both_flanged, both_free)", spec.EndCorrection)
		}
		return b, nil
	})
}

func (b PortedBox) Kind() BoxKind { return KindPorted }

func (b PortedBox) Validate(d Driver) error {
	var errs FieldErrors
	if b.VbM3 <= 0 {
		errs = append(errs, FieldError{"vb_l", "box volume must be positive"})
	}
	if b.FbHz <= 0 {
		errs = append(errs, FieldError{"fb_hz", "tuning frequency must be positive"})
	}
	if b.PortDiaM <= 0 {
		errs = append(errs, FieldError{"port.diameter_mm", "port diameter must be positive"})
	}
	if b.PortCount < 1 || b.PortCount > 8 {
		errs = append(errs, FieldError{"port.count", "port count must be between 1 and 8"})
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

// PortAreaM2 is the total port cross-section.
func (b PortedBox) PortAreaM2() float64 {
	r := b.PortDiaM / 2
	return float64(b.PortCount) * math.Pi * r * r
}

// PortLengthM is the physical port length that tunes the box to Fb, after
// subtracting end corrections (EndCorr·a). A non-positive result means the
// port cannot be that short: the tuning is unreachable with this diameter.
func (b PortedBox) PortLengthM() float64 {
	sp := b.PortAreaM2()
	omegaB := 2 * math.Pi * b.FbHz
	leff := speedSound * speedSound * sp / (omegaB * omegaB * b.VbM3)
	k := b.EndCorr
	if k == 0 {
		k = EndCorrOneFlanged
	}
	return leff - k*(b.PortDiaM/2)
}

func (b PortedBox) Load(omega float64, d Driver) BoxLoad {
	cab := b.VbM3 / (rho0 * speedSound * speedSound)
	omegaB := 2 * math.Pi * b.FbHz
	// Port acoustic mass chosen to resonate with Cab exactly at Fb.
	mapAc := 1 / (omegaB * omegaB * cab)

	zp := complex(0, omega*mapAc) // port branch (mass)
	zc := complex(0, -1/(omega*cab))
	if b.Qa > 0 {
		zc += complex(1/(omegaB*cab*b.Qa), 0)
	}

	// Parallel combination of compliance, port, and (optional) leakage.
	y := 1/zc + 1/zp
	if b.Ql > 0 {
		ral := b.Ql / (omegaB * cab)
		y += complex(1/ral, 0)
	}
	zpar := 1 / y

	return BoxLoad{
		Zab: zpar,
		Radiators: []Radiator{{
			Name: "port",
			// See solve.go: box pressure p = -Uc·Zpar, port outflow p/Zp.
			URatio: -zpar / zp,
			AreaM2: b.PortAreaM2(),
		}},
	}
}
