package physics

import (
	"math"
	"math/cmplx"
)

// Input configures a simulation run.
type Input struct {
	VoltageRMS float64   // drive level; 2.83 V ≡ 1 W into 8 Ω
	FreqHz     []float64 // evaluation grid, ascending (see LogSpace)
}

// RadiatorCurve is a per-frequency output for one auxiliary radiator.
type RadiatorCurve struct {
	Name       string
	VelocityMS []float64 // air velocity magnitude in the aperture
}

// Result holds all simulation curves on the Input grid. SI units.
type Result struct {
	FreqHz            []float64
	SPLdB             []float64 // half-space, 1 m, at Input.VoltageRMS
	SPLPhaseDeg       []float64 // far-field pressure phase (for coherent sums)
	ImpedanceOhm      []float64
	ImpedancePhaseDeg []float64
	ExcursionM        []float64 // peak one-way cone displacement
	GroupDelayS       []float64
	Radiators         []RadiatorCurve

	// pressure keeps the complex far-field response for metric helpers.
	pressure []complex128
}

// Simulate runs the lumped-element model of driver d in box b over the grid.
//
// Electrical/mechanical circuit per angular frequency ω (s = jω):
//
//	E = I·(Re + sLe) + Bl·v        (electrical mesh)
//	Bl·I = Zm·v                     (mechanical mesh)
//	Zm = Rms + sMms + 1/(sCms) + Sd²·Zab
//
// giving cone velocity v = E·Bl / ((Re+sLe)·Zm + Bl²) and input impedance
// Ze = (Re+sLe) + Bl²/Zm. The box supplies Zab and the port/terminus
// volume-velocity ratios; total radiated volume velocity is Uc·(1 + Σ URatio)
// and far-field half-space pressure at 1 m is p = sρ₀/(2π)·U_total.
func Simulate(d Driver, b BoxModel, in Input) (*Result, error) {
	if err := b.Validate(d); err != nil {
		return nil, err
	}
	n := len(in.FreqHz)
	res := &Result{
		FreqHz:            in.FreqHz,
		SPLdB:             make([]float64, n),
		SPLPhaseDeg:       make([]float64, n),
		ImpedanceOhm:      make([]float64, n),
		ImpedancePhaseDeg: make([]float64, n),
		ExcursionM:        make([]float64, n),
		GroupDelayS:       make([]float64, n),
		pressure:          make([]complex128, n),
	}

	for i, f := range in.FreqHz {
		omega := 2 * math.Pi * f
		s := complex(0, omega)
		load := b.Load(omega, d)

		zm := complex(d.RmsNSPerM, 0) +
			s*complex(d.MmsKg, 0) +
			1/(s*complex(d.CmsMPerN, 0)) +
			complex(d.SdM2*d.SdM2, 0)*load.Zab

		zel := complex(d.ReOhm, 0) + s*complex(d.LeH, 0)
		bl := complex(d.BlTM, 0)

		v := complex(in.VoltageRMS, 0) * bl / (zel*zm + bl*bl)
		uc := complex(d.SdM2, 0) * v

		ze := zel + bl*bl/zm
		res.ImpedanceOhm[i] = cmplx.Abs(ze)
		res.ImpedancePhaseDeg[i] = cmplx.Phase(ze) * 180 / math.Pi

		// Peak displacement from RMS velocity: x_peak = √2·|v|/ω.
		res.ExcursionM[i] = math.Sqrt2 * cmplx.Abs(v) / omega

		uTotal := uc
		if len(res.Radiators) == 0 && len(load.Radiators) > 0 {
			for _, rad := range load.Radiators {
				res.Radiators = append(res.Radiators, RadiatorCurve{
					Name:       rad.Name,
					VelocityMS: make([]float64, n),
				})
			}
		}
		for j, rad := range load.Radiators {
			uRad := rad.URatio * uc
			uTotal += uRad
			if rad.AreaM2 > 0 {
				res.Radiators[j].VelocityMS[i] = cmplx.Abs(uRad) / rad.AreaM2
			}
		}

		p := s * complex(rho0/(2*math.Pi*refDistance), 0) * uTotal
		res.pressure[i] = p
		res.SPLdB[i] = 20 * math.Log10(math.Max(cmplx.Abs(p), 1e-30)/pRef)
		res.SPLPhaseDeg[i] = cmplx.Phase(p) * 180 / math.Pi
	}

	res.GroupDelayS = groupDelay(in.FreqHz, res.pressure)
	return res, nil
}

// groupDelay computes τ = -dφ/dω from the unwrapped phase of h by central
// differences (one-sided at the ends).
func groupDelay(freqHz []float64, h []complex128) []float64 {
	n := len(h)
	if n < 3 {
		return make([]float64, n)
	}
	phase := make([]float64, n)
	prev := cmplx.Phase(h[0])
	phase[0] = prev
	offset := 0.0
	for i := 1; i < n; i++ {
		cur := cmplx.Phase(h[i])
		d := cur - prev
		if d > math.Pi {
			offset -= 2 * math.Pi
		} else if d < -math.Pi {
			offset += 2 * math.Pi
		}
		phase[i] = cur + offset
		prev = cur
	}
	tau := make([]float64, n)
	for i := range tau {
		lo, hi := i-1, i+1
		if lo < 0 {
			lo = 0
		}
		if hi > n-1 {
			hi = n - 1
		}
		dOmega := 2 * math.Pi * (freqHz[hi] - freqHz[lo])
		tau[i] = -(phase[hi] - phase[lo]) / dOmega
	}
	return tau
}
