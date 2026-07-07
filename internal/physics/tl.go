package physics

import (
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
)

// TLSegment is one duct section of a transmission line, driver end first.
// A tapered segment (AreaEnd ≠ AreaStart) is subdivided into uniform steps.
type TLSegment struct {
	LengthM     float64
	AreaStartM2 float64
	AreaEndM2   float64
	// Stuffing is the fill's flow resistivity in Pa·s/m² per metre (rayls/m);
	// 0 = empty duct. Typical polyfill: ~300 light, ~700 medium, ~1500 dense.
	StuffingRaylsPerM float64
}

// TLBox is a transmission-line enclosure modeled with the telegrapher's
// equations: each duct section contributes a 2×2 complex transfer matrix
// [p1;U1] = M·[p2;U2] with series impedance z = (jωρ₀+σ)/S and shunt
// admittance y = jωS/(ρ₀c²) per metre, Γ = √(zy), Z0 = √(z/y).
//
// The driver sits at the line entrance (offset driver positions are a later
// refinement); the far end is an open terminus radiating like a flanged
// piston, or closed.
type TLBox struct {
	Segments []TLSegment
	EndOpen  bool
}

const (
	tlMaxSegments = 8
	// Tapered segments are stepped into this many uniform slices.
	tlTaperSteps = 8
)

func init() {
	registerBox(KindTL, func(raw json.RawMessage) (BoxModel, error) {
		var spec struct {
			Segments []struct {
				LengthMM          float64  `json:"length_mm"`
				AreaCm2           float64  `json:"area_cm2"`
				AreaStartCm2      float64  `json:"area_start_cm2"`
				AreaEndCm2        float64  `json:"area_end_cm2"`
				StuffingRaylsPerM *float64 `json:"stuffing_rayls_per_m"`
			} `json:"segments"`
			End string `json:"end"` // "open" (default) or "closed"
		}
		if err := json.Unmarshal(raw, &spec); err != nil {
			return nil, fmt.Errorf("invalid tl box spec: %w", err)
		}
		b := TLBox{EndOpen: spec.End != "closed"}
		for _, s := range spec.Segments {
			start, end := s.AreaStartCm2, s.AreaEndCm2
			if s.AreaCm2 > 0 {
				start, end = s.AreaCm2, s.AreaCm2
			}
			if end == 0 {
				end = start
			}
			seg := TLSegment{
				LengthM:     s.LengthMM / 1000,
				AreaStartM2: start / 1e4,
				AreaEndM2:   end / 1e4,
			}
			if s.StuffingRaylsPerM != nil {
				seg.StuffingRaylsPerM = *s.StuffingRaylsPerM
			}
			b.Segments = append(b.Segments, seg)
		}
		return b, nil
	})
}

func (b TLBox) Kind() BoxKind { return KindTL }

func (b TLBox) Validate(d Driver) error {
	var errs FieldErrors
	if len(b.Segments) < 1 || len(b.Segments) > tlMaxSegments {
		errs = append(errs, FieldError{"segments", fmt.Sprintf("need 1 to %d segments", tlMaxSegments)})
	}
	for i, s := range b.Segments {
		f := fmt.Sprintf("segments[%d]", i)
		if s.LengthM <= 0 || s.LengthM > 10 {
			errs = append(errs, FieldError{f + ".length_mm", "length must be in (0, 10000] mm"})
		}
		if s.AreaStartM2 <= 0 || s.AreaEndM2 <= 0 {
			errs = append(errs, FieldError{f + ".area_cm2", "cross-section area must be positive"})
		}
		if s.StuffingRaylsPerM < 0 || s.StuffingRaylsPerM > 1e5 {
			errs = append(errs, FieldError{f + ".stuffing_rayls_per_m", "stuffing must be in [0, 100000] rayls/m"})
		}
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

// TotalLengthM is the physical duct length.
func (b TLBox) TotalLengthM() float64 {
	sum := 0.0
	for _, s := range b.Segments {
		sum += s.LengthM
	}
	return sum
}

// TerminusAreaM2 is the radiating area at the line's far end.
func (b TLBox) TerminusAreaM2() float64 {
	if len(b.Segments) == 0 {
		return 0
	}
	return b.Segments[len(b.Segments)-1].AreaEndM2
}

// QuarterWaveHz is the empty-line fundamental estimate c/(4L).
func (b TLBox) QuarterWaveHz() float64 {
	l := b.TotalLengthM()
	if l <= 0 {
		return 0
	}
	return speedSound / (4 * l)
}

// mat2 is a 2×2 complex matrix in row-major order.
type mat2 [4]complex128

func (m mat2) mul(n mat2) mat2 {
	return mat2{
		m[0]*n[0] + m[1]*n[2], m[0]*n[1] + m[1]*n[3],
		m[2]*n[0] + m[3]*n[2], m[2]*n[1] + m[3]*n[3],
	}
}

// sectionMatrix is the transfer matrix of a uniform lossy duct.
func sectionMatrix(omega, lengthM, areaM2, stuffing float64) mat2 {
	z := complex(stuffing/areaM2, omega*rho0/areaM2)           // series, per metre
	y := complex(0, omega*areaM2/(rho0*speedSound*speedSound)) // shunt, per metre
	gamma := cmplx.Sqrt(z * y)                                 // Re ≥ 0 (principal root)
	z0 := cmplx.Sqrt(z / y)
	gl := gamma * complex(lengthM, 0)
	ch, sh := cmplx.Cosh(gl), cmplx.Sinh(gl)
	return mat2{ch, z0 * sh, sh / z0, ch}
}

// chainMatrix multiplies the section matrices from driver end to terminus.
func (b TLBox) chainMatrix(omega float64) mat2 {
	m := mat2{1, 0, 0, 1}
	for _, s := range b.Segments {
		steps := 1
		if s.AreaStartM2 != s.AreaEndM2 {
			steps = tlTaperSteps
		}
		dl := s.LengthM / float64(steps)
		for k := 0; k < steps; k++ {
			// Area at the middle of this slice, linear taper.
			t := (float64(k) + 0.5) / float64(steps)
			area := s.AreaStartM2 + t*(s.AreaEndM2-s.AreaStartM2)
			m = m.mul(sectionMatrix(omega, dl, area, s.StuffingRaylsPerM))
		}
	}
	return m
}

// terminusRadiation is the flanged-piston radiation impedance of the open
// end: Zrad = ρ₀c/S · ((ka)²/2 + j·0.85·ka), a = √(S/π).
func terminusRadiation(omega, areaM2 float64) complex128 {
	a := math.Sqrt(areaM2 / math.Pi)
	ka := omega * a / speedSound
	scale := rho0 * speedSound / areaM2
	return complex(scale*ka*ka/2, scale*0.85*ka)
}

func (b TLBox) Load(omega float64, d Driver) BoxLoad {
	m := b.chainMatrix(omega)
	a, bb, c, dd := m[0], m[1], m[2], m[3]

	if !b.EndOpen {
		// Closed end: U2 = 0 → Zin = A/C.
		return BoxLoad{Zab: a / c}
	}

	st := b.TerminusAreaM2()
	zrad := terminusRadiation(omega, st)
	zin := (a*zrad + bb) / (c*zrad + dd)
	return BoxLoad{
		Zab: zin,
		Radiators: []Radiator{{
			Name: "terminus",
			// U1 = -Uc (solver convention); U2/U1 = 1/(C·Zrad + D).
			URatio: -1 / (c*zrad + dd),
			AreaM2: st,
		}},
	}
}
