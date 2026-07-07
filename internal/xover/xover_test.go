package xover

import (
	"math"
	"math/cmplx"
	"strings"
	"testing"
)

func logGrid(minHz, maxHz float64, n int) []float64 {
	g := make([]float64, n)
	for i := range g {
		g[i] = minHz * math.Pow(maxHz/minHz, float64(i)/float64(n-1))
	}
	return g
}

// flatWay is an ideal driver: flat 90 dB response, zero phase, resistive Z.
func flatWay(name string, network Network, rOhm float64, grid []float64) Way {
	mag := make([]float64, len(grid))
	ph := make([]float64, len(grid))
	ohm := make([]float64, len(grid))
	for i := range grid {
		mag[i], ohm[i] = 90, rOhm
	}
	return Way{
		Name: name, Network: network,
		SPL: Curve{FreqHz: grid, MagDB: mag, PhaseDeg: ph},
		Z:   ImpCurve{FreqHz: grid, Ohm: ohm, PhaseDeg: ph},
	}
}

// TestFirstOrderAnalytic: a series inductor into resistive load is exactly
// H = R/(R + jωL).
func TestFirstOrderAnalytic(t *testing.T) {
	const r, fc = 8.0, 2000.0
	n, err := GenerateLowpass(Butterworth, 1, fc, r)
	if err != nil {
		t.Fatal(err)
	}
	l := n.Stages[0].Elements[0].Value
	if want := r / (2 * math.Pi * fc); math.Abs(l-want)/want > 1e-12 {
		t.Fatalf("L = %g, want %g", l, want)
	}
	for _, f := range []float64{100, fc, 10 * fc} {
		omega := 2 * math.Pi * f
		got := n.Transfer(omega, complex(r, 0))
		want := complex(r, 0) / complex(r, omega*l)
		if cmplx.Abs(got-want) > 1e-12 {
			t.Errorf("H(%g Hz) = %v, want %v", f, got, want)
		}
	}
}

// TestGeneratedLaddersMatchTargets: every generated ladder, terminated in
// its design resistance, must reproduce the analytic alignment magnitude.
func TestGeneratedLaddersMatchTargets(t *testing.T) {
	const r, fc = 8.0, 2000.0
	grid := logGrid(100, 40000, 200)

	cases := []struct {
		align Alignment
		order int
	}{
		{Butterworth, 1}, {Butterworth, 2}, {Butterworth, 3}, {Butterworth, 4},
		{LinkwitzRiley, 2}, {LinkwitzRiley, 4},
	}
	for _, tc := range cases {
		for _, highpass := range []bool{false, true} {
			var n Network
			var err error
			if highpass {
				n, err = GenerateHighpass(tc.align, tc.order, fc, r)
			} else {
				n, err = GenerateLowpass(tc.align, tc.order, fc, r)
			}
			if err != nil {
				t.Fatalf("%s%d hp=%v: %v", tc.align, tc.order, highpass, err)
			}
			target, err := TargetMagDB(tc.align, tc.order, highpass, fc, grid)
			if err != nil {
				t.Fatal(err)
			}
			for i, f := range grid {
				h := n.Transfer(2*math.Pi*f, complex(r, 0))
				got := 20 * math.Log10(cmplx.Abs(h))
				if got < -70 && target[i] < -70 {
					continue // both deep in the stopband
				}
				if math.Abs(got-target[i]) > 0.05 {
					t.Fatalf("%s%d hp=%v at %.0f Hz: ladder %.3f dB, target %.3f dB",
						tc.align, tc.order, highpass, f, got, target[i])
				}
			}
		}
	}
}

// TestLR4SumsFlat: the defining property of Linkwitz-Riley — LP+HP at the
// same fc sum flat with both ways in the same polarity.
func TestLR4SumsFlat(t *testing.T) {
	const r, fc = 8.0, 2000.0
	grid := logGrid(200, 20000, 200)
	lp, _ := GenerateLowpass(LinkwitzRiley, 4, fc, r)
	hp, _ := GenerateHighpass(LinkwitzRiley, 4, fc, r)

	res, err := Simulate([]Way{
		flatWay("woofer", lp, r, grid),
		flatWay("tweeter", hp, r, grid),
	}, grid)
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range grid {
		if math.Abs(res.SummedDB[i]-90) > 0.1 {
			t.Fatalf("LR4 sum at %.0f Hz = %.3f dB, want 90 ±0.1", f, res.SummedDB[i])
		}
	}
	// Reverse null: flipping the tweeter must carve a deep notch at fc.
	if res.NullDepthDB < 30 {
		t.Errorf("LR4 null depth = %.1f dB, want ≥ 30", res.NullDepthDB)
	}
}

// TestLR2SumsFlatInverted: LR2 sums flat with one way inverted.
func TestLR2SumsFlatInverted(t *testing.T) {
	const r, fc = 8.0, 2000.0
	grid := logGrid(200, 20000, 200)
	lp, _ := GenerateLowpass(LinkwitzRiley, 2, fc, r)
	hp, _ := GenerateHighpass(LinkwitzRiley, 2, fc, r)

	tweeter := flatWay("tweeter", hp, r, grid)
	tweeter.Inverted = true
	res, err := Simulate([]Way{flatWay("woofer", lp, r, grid), tweeter}, grid)
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range grid {
		if math.Abs(res.SummedDB[i]-90) > 0.1 {
			t.Fatalf("LR2 inverted sum at %.0f Hz = %.3f dB, want 90 ±0.1", f, res.SummedDB[i])
		}
	}
}

// TestAmpLoad: two 8Ω ways in parallel through their filters — near fc both
// branches conduct; far below, the tweeter branch blocks and the woofer
// passes, so the load approaches each driver alone in its passband.
func TestAmpLoad(t *testing.T) {
	const r, fc = 8.0, 2000.0
	grid := logGrid(100, 20000, 120)
	lp, _ := GenerateLowpass(LinkwitzRiley, 4, fc, r)
	hp, _ := GenerateHighpass(LinkwitzRiley, 4, fc, r)
	res, err := Simulate([]Way{
		flatWay("woofer", lp, r, grid),
		flatWay("tweeter", hp, r, grid),
	}, grid)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.AmpLoadOhm[0]-r)/r > 0.15 {
		t.Errorf("low-frequency amp load = %.2f Ω, want ≈ %g", res.AmpLoadOhm[0], r)
	}
	if res.MinAmpLoadOhm < 3 {
		t.Errorf("min amp load %.2f Ω suspiciously low for two 8Ω ways", res.MinAmpLoadOhm)
	}
}

// TestLevelTrimAndSnap: level trim shifts a way; snapping stays within one
// E-series step.
func TestLevelTrimAndSnap(t *testing.T) {
	if got := SnapE(0.00033, 12); math.Abs(got-0.00033) > 1e-12 {
		t.Errorf("0.33 mH is already E12, got %g", got)
	}
	if got := SnapE(9.6e-6, 12); math.Abs(got-10e-6) > 1e-12 {
		t.Errorf("9.6 µF should snap to 10 µF, got %g", got)
	}
	if got := SnapE(3.5e-3, 24); math.Abs(got-3.6e-3) > 1e-9 {
		t.Errorf("3.5 mH should snap to 3.6 mH in E24, got %g", got)
	}

	n, _ := GenerateLowpass(Butterworth, 2, 2000, 8)
	snapped := SnapNetwork(n, 12)
	for i := range n.Stages {
		v, s := n.Stages[i].Elements[0].Value, snapped.Stages[i].Elements[0].Value
		if ratio := s / v; ratio < 0.8 || ratio > 1.25 {
			t.Errorf("snap moved %g to %g (ratio %.2f)", v, s, ratio)
		}
	}
}

// TestParseFRDAndZMA: tolerant parsing of the common text formats.
func TestParseFRDAndZMA(t *testing.T) {
	frd := `* Exported by MeasureTool
Freq(Hz)  SPL(dB)  Phase(deg)
100  85.2  12.0
200, 86.1, 8.5
400  87.0  3.2
800  88.4  -1.0
1600 89.0  -6.6
3200 88.2  -14.0
6400 86.5  -25.0
12800 83.1 -40.0
`
	c, err := ParseFRD(strings.NewReader(frd))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.FreqHz) != 8 || c.MagDB[1] != 86.1 || c.PhaseDeg[3] != -1.0 {
		t.Errorf("parsed %+v", c)
	}

	if _, err := ParseFRD(strings.NewReader("1 2\n3 4\n")); err == nil {
		t.Error("expected too-few-points error")
	}
	if _, err := ParseZMA(strings.NewReader(strings.Repeat("100 -5 0\n", 10))); err == nil {
		t.Error("expected negative impedance rejection")
	}

	// interp: log-frequency midpoint of 100→400 is 200.
	if got := interp([]float64{100, 400}, []float64{0, 10}, 200); math.Abs(got-5) > 1e-9 {
		t.Errorf("interp midpoint = %g, want 5", got)
	}
}
