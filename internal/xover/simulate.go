package xover

import (
	"fmt"
	"math"
	"math/cmplx"
)

// Curve is an acoustic response: magnitude in dB SPL plus phase.
type Curve struct {
	FreqHz   []float64
	MagDB    []float64
	PhaseDeg []float64
}

// ImpCurve is an electrical impedance sweep.
type ImpCurve struct {
	FreqHz   []float64
	Ohm      []float64
	PhaseDeg []float64
}

// Way is one driver branch of the crossover.
type Way struct {
	Name     string
	Network  Network
	Inverted bool
	LevelDB  float64 // gain trim applied to the acoustic response
	SPL      Curve   // driver's raw acoustic response
	Z        ImpCurve
}

// WayResult is the filtered acoustic output of one way on the shared grid.
type WayResult struct {
	Name     string
	SPLdB    []float64
	PhaseDeg []float64
}

// Result carries every curve of a crossover simulation.
type Result struct {
	FreqHz []float64
	Ways   []WayResult
	// SummedDB is the coherent (complex) sum of all ways.
	SummedDB []float64
	// NulledDB is the sum with the last way's polarity flipped — the classic
	// reverse-null check: a deep notch at the crossover frequency indicates
	// good phase tracking.
	NulledDB []float64
	// AmpLoadOhm is the parallel combination of all way input impedances.
	AmpLoadOhm []float64
	// MinAmpLoadOhm and its frequency flag amplifier-unfriendly designs.
	MinAmpLoadOhm  float64
	MinAmpLoadAtHz float64
	NullDepthDB    float64 // max(Summed - Nulled) over the grid
}

// Simulate filters each way through its network (terminated in that way's
// complex impedance) and sums the acoustic outputs coherently.
func Simulate(ways []Way, grid []float64) (*Result, error) {
	if len(ways) < 1 || len(ways) > 4 {
		return nil, fmt.Errorf("1 to 4 ways supported")
	}
	for i := range ways {
		if err := ways[i].Network.Validate(); err != nil {
			return nil, fmt.Errorf("way %d: %w", i+1, err)
		}
		if len(ways[i].SPL.FreqHz) < 2 || len(ways[i].Z.FreqHz) < 2 {
			return nil, fmt.Errorf("way %d: response and impedance data required", i+1)
		}
	}

	res := &Result{
		FreqHz:     grid,
		SummedDB:   make([]float64, len(grid)),
		NulledDB:   make([]float64, len(grid)),
		AmpLoadOhm: make([]float64, len(grid)),
	}
	pressures := make([][]complex128, len(ways))
	for w, way := range ways {
		res.Ways = append(res.Ways, WayResult{
			Name:     way.Name,
			SPLdB:    make([]float64, len(grid)),
			PhaseDeg: make([]float64, len(grid)),
		})
		pressures[w] = make([]complex128, len(grid))
	}

	res.MinAmpLoadOhm = math.Inf(1)
	for i, f := range grid {
		omega := 2 * math.Pi * f
		yAmp := complex(0, 0)
		for w := range ways {
			way := &ways[w]
			zd := way.Z.at(f)
			h := way.Network.Transfer(omega, zd)

			mag := way.SPL.magAt(f) + way.LevelDB + 20*math.Log10(math.Max(cmplx.Abs(h), 1e-12))
			ph := way.SPL.phaseAt(f) + phaseDeg(h)
			if way.Inverted {
				ph += 180
			}
			res.Ways[w].SPLdB[i] = mag
			res.Ways[w].PhaseDeg[i] = normDeg(ph)

			p := cmplx.Rect(math.Pow(10, mag/20), ph*math.Pi/180)
			pressures[w][i] = p

			yAmp += 1 / way.Network.InputImpedance(omega, zd)
		}

		sum, nulled := complex(0, 0), complex(0, 0)
		for w := range ways {
			sum += pressures[w][i]
			if w == len(ways)-1 {
				nulled -= pressures[w][i]
			} else {
				nulled += pressures[w][i]
			}
		}
		res.SummedDB[i] = 20 * math.Log10(math.Max(cmplx.Abs(sum), 1e-12))
		res.NulledDB[i] = 20 * math.Log10(math.Max(cmplx.Abs(nulled), 1e-12))

		load := cmplx.Abs(1 / yAmp)
		res.AmpLoadOhm[i] = load
		if load < res.MinAmpLoadOhm {
			res.MinAmpLoadOhm, res.MinAmpLoadAtHz = load, f
		}
	}

	for i := range grid {
		if d := res.SummedDB[i] - res.NulledDB[i]; d > res.NullDepthDB {
			res.NullDepthDB = d
		}
	}
	return res, nil
}

func normDeg(d float64) float64 {
	d = math.Mod(d+180, 360)
	if d < 0 {
		d += 360
	}
	return d - 180
}

// --- interpolation on measurement grids --------------------------------------

// magAt log-frequency-interpolates the magnitude at f, clamping at the ends.
func (c Curve) magAt(f float64) float64 { return interp(c.FreqHz, c.MagDB, f) }

func (c Curve) phaseAt(f float64) float64 {
	if len(c.PhaseDeg) != len(c.FreqHz) {
		return 0 // magnitude-only data (minimum info); sums become approximate
	}
	return interp(c.FreqHz, c.PhaseDeg, f)
}

// at returns the complex impedance at f.
func (z ImpCurve) at(f float64) complex128 {
	mag := interp(z.FreqHz, z.Ohm, f)
	ph := 0.0
	if len(z.PhaseDeg) == len(z.FreqHz) {
		ph = interp(z.FreqHz, z.PhaseDeg, f)
	}
	return cmplx.Rect(mag, ph*math.Pi/180)
}

// interp linearly interpolates y(f) in log-frequency, clamping outside the
// data range. xs must be ascending.
func interp(xs, ys []float64, f float64) float64 {
	n := len(xs)
	if n == 0 {
		return 0
	}
	if f <= xs[0] {
		return ys[0]
	}
	if f >= xs[n-1] {
		return ys[n-1]
	}
	lo, hi := 0, n-1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if xs[mid] <= f {
			lo = mid
		} else {
			hi = mid
		}
	}
	t := math.Log(f/xs[lo]) / math.Log(xs[hi]/xs[lo])
	return ys[lo] + t*(ys[hi]-ys[lo])
}
