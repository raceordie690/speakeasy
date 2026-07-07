package xover

import (
	"fmt"
	"math"
)

// Alignment names a filter family for the generator and target curves.
type Alignment string

const (
	Butterworth   Alignment = "butterworth" // maximally flat magnitude
	LinkwitzRiley Alignment = "lr"          // -6 dB at fc, sums flat with its mirror
)

// polynomial returns the normalized all-pole denominator P(s) of the
// alignment, descending powers, monic, P(0)=1.
func polynomial(a Alignment, order int) ([]float64, error) {
	r2 := math.Sqrt2
	switch {
	case a == Butterworth && order == 1:
		return []float64{1, 1}, nil
	case a == Butterworth && order == 2:
		return []float64{1, r2, 1}, nil
	case a == Butterworth && order == 3:
		return []float64{1, 2, 2, 1}, nil
	case a == Butterworth && order == 4:
		return []float64{1, 2.6131259297527530, 3.4142135623730950, 2.6131259297527530, 1}, nil
	case a == LinkwitzRiley && order == 2:
		// (s+1)²
		return []float64{1, 2, 1}, nil
	case a == LinkwitzRiley && order == 4:
		// (s² + √2·s + 1)²
		return []float64{1, 2 * r2, 4, 2 * r2, 1}, nil
	}
	return nil, fmt.Errorf("unsupported alignment %s order %d", a, order)
}

// synthesizeLP turns P(s) into normalized ladder element values (ω0=1, R=1)
// by continued-fraction expansion, singly terminated (ideal voltage source).
// The returned slice is amplifier-side first, alternating series-L / shunt-C
// starting with a series inductor.
//
// Expansion runs from the load side: split P into even and odd parts; for
// even order expand Y = even/odd (first element is the shunt C next to the
// load), for odd order expand Z = odd/even (series L next to the load).
func synthesizeLP(p []float64) ([]float64, error) {
	n := len(p) - 1
	// Split into even/odd-power coefficient polynomials (descending).
	even, odd := []float64{}, []float64{}
	for i, c := range p {
		power := n - i
		if power%2 == 0 {
			even = append(even, c)
		} else {
			odd = append(odd, c)
		}
	}
	// Represent polynomials in s² with an implicit extra factor s for odd:
	// even(s) = Σ even[i]·s^(2k), odd(s) = s·Σ odd[i]·s^(2k).
	num, den := odd, even // Z = odd/even for odd order
	if n%2 == 0 {
		num, den = even, odd // Y = even/odd for even order
	}

	values := make([]float64, 0, n)
	for k := 0; k < n; k++ {
		if len(num) == 0 || len(den) == 0 || den[0] == 0 {
			return nil, fmt.Errorf("ladder synthesis failed at element %d", k+1)
		}
		q := num[0] / den[0]
		values = append(values, q)
		// remainder = num − q·s·den. Coefficients pair index-by-index (both
		// descend in steps of s²; multiplying den by s aligns the powers),
		// and the leading term cancels by construction.
		rem := make([]float64, len(num)-1)
		for i := 1; i < len(num); i++ {
			v := num[i]
			if i < len(den) {
				v -= q * den[i]
			}
			rem[i-1] = v
		}
		num, den = den, rem
	}
	// values are load-side first; reverse for amp-side first.
	for i, j := 0, len(values)-1; i < j; i, j = i+1, j-1 {
		values[i], values[j] = values[j], values[i]
	}
	return values, nil
}

// GenerateLowpass builds a singly-terminated ladder low-pass (series L
// first) for load resistance R and corner fc.
func GenerateLowpass(a Alignment, order int, fcHz, rOhm float64) (Network, error) {
	p, err := polynomial(a, order)
	if err != nil {
		return Network{}, err
	}
	values, err := synthesizeLP(p)
	if err != nil {
		return Network{}, err
	}
	omega := 2 * math.Pi * fcHz
	var n Network
	for i, v := range values {
		if i%2 == 0 { // series inductor
			n.Stages = append(n.Stages, Stage{Elements: []Element{
				{Kind: Inductor, Value: v * rOhm / omega},
			}})
		} else { // shunt capacitor
			n.Stages = append(n.Stages, Stage{Shunt: true, Elements: []Element{
				{Kind: Capacitor, Value: v / (rOhm * omega)},
			}})
		}
	}
	return n, nil
}

// GenerateHighpass applies the low-pass→high-pass transform s→1/s to the
// synthesized ladder: series L(l) → series C = 1/(l·ω0·R), shunt C(c) →
// shunt L = R/(c·ω0).
func GenerateHighpass(a Alignment, order int, fcHz, rOhm float64) (Network, error) {
	p, err := polynomial(a, order)
	if err != nil {
		return Network{}, err
	}
	values, err := synthesizeLP(p)
	if err != nil {
		return Network{}, err
	}
	omega := 2 * math.Pi * fcHz
	var n Network
	for i, v := range values {
		if i%2 == 0 { // was series inductor → series capacitor
			n.Stages = append(n.Stages, Stage{Elements: []Element{
				{Kind: Capacitor, Value: 1 / (v * rOhm * omega)},
			}})
		} else { // was shunt capacitor → shunt inductor
			n.Stages = append(n.Stages, Stage{Shunt: true, Elements: []Element{
				{Kind: Inductor, Value: rOhm / (v * omega)},
			}})
		}
	}
	return n, nil
}

// TargetMagDB returns the ideal filter magnitude (dB) on the grid, for
// overlaying design targets on the filtered response.
func TargetMagDB(a Alignment, order int, highpass bool, fcHz float64, grid []float64) ([]float64, error) {
	out := make([]float64, len(grid))
	for i, f := range grid {
		x := f / fcHz
		if highpass {
			x = fcHz / f
		}
		var mag float64
		switch a {
		case Butterworth:
			if order < 1 || order > 4 {
				return nil, fmt.Errorf("butterworth order 1-4 supported")
			}
			mag = 1 / math.Sqrt(1+math.Pow(x, float64(2*order)))
		case LinkwitzRiley:
			if order != 2 && order != 4 {
				return nil, fmt.Errorf("lr order 2 or 4 supported")
			}
			// LR(n) is a squared Butterworth of half the order.
			half := order / 2
			bw := 1 / math.Sqrt(1+math.Pow(x, float64(2*half)))
			mag = bw * bw
		default:
			return nil, fmt.Errorf("unknown alignment %q", a)
		}
		out[i] = 20 * math.Log10(mag)
	}
	return out, nil
}

// --- E-series snapping --------------------------------------------------------

var e12 = []float64{1.0, 1.2, 1.5, 1.8, 2.2, 2.7, 3.3, 3.9, 4.7, 5.6, 6.8, 8.2}
var e24 = []float64{1.0, 1.1, 1.2, 1.3, 1.5, 1.6, 1.8, 2.0, 2.2, 2.4, 2.7, 3.0,
	3.3, 3.6, 3.9, 4.3, 4.7, 5.1, 5.6, 6.2, 6.8, 7.5, 8.2, 9.1}

// SnapE returns the nearest standard value from the E12 or E24 series
// (nearest in log space, checking adjacent decades).
func SnapE(value float64, series int) float64 {
	if value <= 0 {
		return value
	}
	mantissas := e12
	if series == 24 {
		mantissas = e24
	}
	exp := math.Floor(math.Log10(value))
	best, bestErr := value, math.Inf(1)
	for _, e := range []float64{exp - 1, exp, exp + 1} {
		scale := math.Pow(10, e)
		for _, m := range mantissas {
			cand := m * scale
			if err := math.Abs(math.Log(cand / value)); err < bestErr {
				best, bestErr = cand, err
			}
		}
	}
	return best
}

// SnapNetwork returns a copy with every component snapped to the series.
func SnapNetwork(n Network, series int) Network {
	out := Network{Stages: make([]Stage, len(n.Stages))}
	for i, s := range n.Stages {
		out.Stages[i] = Stage{Shunt: s.Shunt, Elements: make([]Element, len(s.Elements))}
		for j, e := range s.Elements {
			out.Stages[i].Elements[j] = Element{Kind: e.Kind, Value: SnapE(e.Value, series)}
		}
	}
	return out
}
