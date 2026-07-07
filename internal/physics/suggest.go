package physics

import (
	"fmt"
	"math"
)

// Suggestion is a recommended enclosure for a driver.
type Suggestion struct {
	Label string
	Box   BoxModel
}

// SuggestSealed returns classic closed-box targets reachable for this driver
// (a target Qtc below the driver's Qts is unreachable in any volume).
func SuggestSealed(d Driver) []Suggestion {
	targets := []struct {
		qtc   float64
		label string
	}{
		{0.577, "Bessel (Qtc 0.58) — tightest transient response"},
		{math.Sqrt2 / 2, "Butterworth (Qtc 0.71) — maximally flat"},
		{1.0, "Chebyshev (Qtc 1.0) — smallest box, +1.25 dB bump"},
	}
	var out []Suggestion
	for _, t := range targets {
		ratio := t.qtc / d.Qts
		alpha := ratio*ratio - 1
		if alpha <= 0.01 { // unreachable or an absurdly large box
			continue
		}
		out = append(out, Suggestion{
			Label: t.label,
			Box:   SealedBox{VbM3: d.VasM3 / alpha},
		})
	}
	return out
}

// SuggestPorted searches (Vb, Fb) with the real simulator (Ql=7 losses) and
// returns the flattest extended alignment and a deeper one that trades up to
// 1 dB of ripple for extension. This adapts to the actual driver rather than
// interpolating lossless alignment tables.
func SuggestPorted(d Driver) []Suggestion {
	grid, err := LogSpace(10, math.Min(2000, d.FsHz*40), 24)
	if err != nil {
		return nil
	}

	type candidate struct {
		box PortedBox
		f3  float64
		// dev is the worst |SPL − ref| in the passband above the knee —
		// unlike Ripple it also catches the sag of oversized extended-shelf
		// alignments, which would otherwise masquerade as "flat".
		dev float64
	}
	ref := RefSPL(d, 2.83)
	var candidates []candidate
	for i := 0; i < 25; i++ {
		vb := d.VasM3 * 0.2 * math.Pow(3.0/0.2, float64(i)/24) // 0.2–3 × Vas, log
		for j := 0; j < 25; j++ {
			fb := d.FsHz * (0.5 + 0.9*float64(j)/24) // 0.5–1.4 × Fs
			box := PortedBox{VbM3: vb, FbHz: fb, PortDiaM: 0.075, PortCount: 1, Ql: 7}
			res, err := Simulate(d, box, Input{VoltageRMS: 2.83, FreqHz: grid})
			if err != nil {
				continue
			}
			f3 := F3(res.FreqHz, res.SPLdB, ref)
			if f3 <= 0 {
				continue
			}
			dev := Ripple(res.SPLdB, ref) // excess above ref, whole band
			hi := math.Min(8*f3, 500)     // stop before Le rolloff territory
			for k, f := range res.FreqHz {
				if f < 1.5*f3 || f > hi {
					continue
				}
				dev = math.Max(dev, math.Abs(res.SPLdB[k]-ref))
			}
			candidates = append(candidates, candidate{box, f3, dev})
		}
	}

	pick := func(maxDev float64) *candidate {
		var best *candidate
		for i := range candidates {
			c := &candidates[i]
			if c.dev > maxDev {
				continue
			}
			if best == nil || c.f3 < best.f3 {
				best = c
			}
		}
		return best
	}

	var out []Suggestion
	flat := pick(0.2)
	if flat == nil {
		flat = pick(0.4)
	}
	if flat != nil {
		out = append(out, Suggestion{
			Label: fmt.Sprintf("Flat — F3 %.0f Hz, ±%.1f dB", flat.f3, flat.dev),
			Box:   flat.box,
		})
	}
	deep := pick(1.5)
	if deep != nil && (flat == nil || deep.f3 < flat.f3*0.97) {
		out = append(out, Suggestion{
			Label: fmt.Sprintf("Deep — F3 %.0f Hz, ±%.1f dB", deep.f3, deep.dev),
			Box:   deep.box,
		})
	}
	return out
}
