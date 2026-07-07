package physics

import (
	"math"
	"testing"
)

// testDriver returns a driver with clean round numbers and Le=0 so results
// can be checked against analytic Thiele/Small transfer functions.
// qts is set via Qes with Qms fixed at 3.0.
func testDriver(t *testing.T, fs, qts float64) Driver {
	t.Helper()
	qms := 3.0
	qes := 1 / (1/qts - 1/qms)
	d := Driver{
		FsHz:  fs,
		Qes:   qes,
		Qms:   qms,
		VasM3: 0.100, // 100 L
		ReOhm: 6.0,
		SdM2:  0.0200, // 200 cm²
		XmaxM: 0.005,
	}
	if err := d.Complete(); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if math.Abs(d.Qts-qts) > 1e-9 {
		t.Fatalf("Qts = %g, want %g", d.Qts, qts)
	}
	return d
}

func simulate(t *testing.T, d Driver, b BoxModel, minHz, maxHz float64) *Result {
	t.Helper()
	grid, err := LogSpace(minHz, maxHz, 96)
	if err != nil {
		t.Fatalf("LogSpace: %v", err)
	}
	res, err := Simulate(d, b, Input{VoltageRMS: 2.83, FreqHz: grid})
	if err != nil {
		t.Fatalf("Simulate: %v", err)
	}
	return res
}

// --- Sealed reference alignments -------------------------------------------

func TestSealedButterworthQtc0707(t *testing.T) {
	// Qts=0.5 in Vb=Vas gives α=1, Qtc=0.707, Fc=Fs·√2: a 2nd-order
	// Butterworth high-pass, so F3 must equal Fc and the passband is flat.
	d := testDriver(t, 30, 0.5)
	b := SealedBox{VbM3: d.VasM3}

	fc := b.Fc(d)
	if got, want := b.Qtc(d), math.Sqrt2/2; math.Abs(got-want) > 1e-6 {
		t.Errorf("Qtc = %g, want %g", got, want)
	}
	if want := 30 * math.Sqrt2; math.Abs(fc-want) > 1e-9 {
		t.Errorf("Fc = %g, want %g", fc, want)
	}

	res := simulate(t, d, b, 5, 2000)
	ref := RefSPL(d, 2.83)

	f3 := F3(res.FreqHz, res.SPLdB, ref)
	if math.Abs(f3-fc)/fc > 0.005 {
		t.Errorf("F3 = %g, want Fc = %g", f3, fc)
	}
	if r := Ripple(res.SPLdB, ref); r > 0.02 {
		t.Errorf("ripple = %g dB, want ~0 (no peaking at Qtc=0.707)", r)
	}
	for i, f := range res.FreqHz {
		if f < 4*fc || f > 1000 {
			continue
		}
		if diff := math.Abs(res.SPLdB[i] - ref); diff > 0.1 {
			t.Errorf("passband not flat at %.1f Hz: %.3f dB from reference", f, diff)
		}
	}

	// Full curve vs the analytic 2nd-order Butterworth high-pass.
	for i, f := range res.FreqHz {
		x := f / fc
		want := ref + 10*math.Log10(math.Pow(x, 4)/(1+math.Pow(x, 4)))
		if math.Abs(res.SPLdB[i]-want) > 0.05 {
			t.Fatalf("SPL at %.2f Hz = %.3f dB, analytic %.3f dB", f, res.SPLdB[i], want)
		}
	}
}

func TestSealedQtc10Peaking(t *testing.T) {
	// α=3 (Vb=Vas/3) with Qts=0.5 gives Qtc=1.0: known +1.25 dB peak.
	d := testDriver(t, 30, 0.5)
	b := SealedBox{VbM3: d.VasM3 / 3}
	if got := b.Qtc(d); math.Abs(got-1.0) > 1e-9 {
		t.Fatalf("Qtc = %g, want 1.0", got)
	}

	res := simulate(t, d, b, 5, 2000)
	ref := RefSPL(d, 2.83)

	// Analytic peak for a 2nd-order high-pass: Q/√(1−1/(4Q²)).
	wantPeak := 20 * math.Log10(1/math.Sqrt(0.75))
	if r := Ripple(res.SPLdB, ref); math.Abs(r-wantPeak) > 0.03 {
		t.Errorf("peak = %.3f dB, want %.3f dB", r, wantPeak)
	}
}

func TestSealedImpedancePeakAtFc(t *testing.T) {
	d := testDriver(t, 30, 0.5)
	b := SealedBox{VbM3: d.VasM3}
	res := simulate(t, d, b, 5, 2000)

	iMax := 0
	for i, z := range res.ImpedanceOhm {
		if z > res.ImpedanceOhm[iMax] {
			iMax = i
		}
	}
	fc := b.Fc(d)
	if math.Abs(res.FreqHz[iMax]-fc)/fc > 0.01 {
		t.Errorf("impedance peak at %g Hz, want Fc = %g Hz", res.FreqHz[iMax], fc)
	}
	// At resonance the motional impedance is Bl²/Rms (lossless box).
	wantZ := d.ReOhm + d.BlTM*d.BlTM/d.RmsNSPerM
	if math.Abs(res.ImpedanceOhm[iMax]-wantZ)/wantZ > 0.01 {
		t.Errorf("impedance peak = %g Ω, want %g Ω", res.ImpedanceOhm[iMax], wantZ)
	}
}

func TestSealedExcursionDCAsymptote(t *testing.T) {
	// At ω→0 peak displacement approaches √2·E·Bl·Ctot/Re with
	// Ctot = Cms/(1+α).
	d := testDriver(t, 30, 0.5)
	b := SealedBox{VbM3: d.VasM3} // α = 1
	res := simulate(t, d, b, 0.5, 100)

	ctot := d.CmsMPerN / 2
	want := math.Sqrt2 * 2.83 * d.BlTM * ctot / d.ReOhm
	got := res.ExcursionM[0] // 0.5 Hz ≈ DC for Fc = 42 Hz
	if math.Abs(got-want)/want > 0.01 {
		t.Errorf("DC excursion = %g m, want %g m", got, want)
	}
}

func TestSealedGroupDelayButterworth(t *testing.T) {
	// Analytic group delay of H(s)=s²/(s²+√2·s+1) normalized to ωc:
	// τ(x)·ωc = √2·(1+x²)/(1+x⁴).
	d := testDriver(t, 30, 0.5)
	b := SealedBox{VbM3: d.VasM3}
	res := simulate(t, d, b, 5, 2000)

	fc := b.Fc(d)
	omegaC := 2 * math.Pi * fc
	for i, f := range res.FreqHz {
		x := f / fc
		if x < 0.3 || x > 3 {
			continue
		}
		want := math.Sqrt2 * (1 + x*x) / (1 + math.Pow(x, 4)) / omegaC
		if math.Abs(res.GroupDelayS[i]-want)/want > 0.02 {
			t.Errorf("group delay at %.1f Hz = %g s, analytic %g s", f, res.GroupDelayS[i], want)
		}
	}
}

// --- Ported reference alignment ---------------------------------------------

// b4Box returns the lossless B4 (4th-order Butterworth) alignment for the
// given driver: h=Fb/Fs=1, α=Vas/Vb=√2, requiring Qts=1/2.6131≈0.3827.
func b4Box(d Driver) PortedBox {
	return PortedBox{
		VbM3:      d.VasM3 / math.Sqrt2,
		FbHz:      d.FsHz,
		PortDiaM:  0.075,
		PortCount: 1,
		// Ql, Qa zero: lossless, as the alignment tables assume.
	}
}

const butterworth4A1 = 2.6131259297527530 // 4th-order Butterworth: a1 = a3

func TestPortedB4Alignment(t *testing.T) {
	d := testDriver(t, 30, 1/butterworth4A1)
	b := b4Box(d)
	res := simulate(t, d, b, 5, 2000)
	ref := RefSPL(d, 2.83)

	// Butterworth: F3 exactly at ω0 = √(ωs·ωb) = ωs.
	f3 := F3(res.FreqHz, res.SPLdB, ref)
	if math.Abs(f3-d.FsHz)/d.FsHz > 0.005 {
		t.Errorf("F3 = %g Hz, want Fb = Fs = %g Hz", f3, d.FsHz)
	}
	if r := Ripple(res.SPLdB, ref); r > 0.02 {
		t.Errorf("ripple = %g dB, want ~0 (maximally flat)", r)
	}

	// Full curve vs analytic |H(jx)|² = x⁸/(1+x⁸).
	for i, f := range res.FreqHz {
		x := f / d.FsHz
		want := ref + 10*math.Log10(math.Pow(x, 8)/(1+math.Pow(x, 8)))
		if math.Abs(res.SPLdB[i]-want) > 0.05 {
			t.Fatalf("SPL at %.2f Hz = %.3f dB, analytic %.3f dB", f, res.SPLdB[i], want)
		}
	}
}

func TestPortedImpedanceTwinPeaks(t *testing.T) {
	d := testDriver(t, 30, 1/butterworth4A1)
	b := b4Box(d)
	res := simulate(t, d, b, 5, 2000)

	fb := ImpedanceMinBetweenPeaks(res.FreqHz, res.ImpedanceOhm)
	if fb == 0 {
		t.Fatal("no twin-peak impedance shape found for a vented box")
	}
	if math.Abs(fb-b.FbHz)/b.FbHz > 0.01 {
		t.Errorf("impedance minimum at %g Hz, want Fb = %g Hz", fb, b.FbHz)
	}
}

func TestPortedExcursionMinimumAtFb(t *testing.T) {
	d := testDriver(t, 30, 1/butterworth4A1)
	b := b4Box(d)
	res := simulate(t, d, b, 5, 2000)

	// Cone unloads below Fb; excursion has a sharp local minimum at Fb.
	iFb := 0
	for i, f := range res.FreqHz {
		if math.Abs(f-b.FbHz) < math.Abs(res.FreqHz[iFb]-b.FbHz) {
			iFb = i
		}
	}
	window := 96 / 3 // a third of an octave each side
	for i := iFb - window; i <= iFb+window; i++ {
		if i == iFb {
			continue
		}
		if res.ExcursionM[i] < res.ExcursionM[iFb] {
			t.Fatalf("excursion at %.1f Hz (%g m) below value at Fb (%g m); expected minimum at Fb",
				res.FreqHz[i], res.ExcursionM[i], res.ExcursionM[iFb])
		}
	}
}

func TestPortedPortVelocityAndLength(t *testing.T) {
	d := testDriver(t, 30, 1/butterworth4A1)
	b := b4Box(d)
	res := simulate(t, d, b, 5, 2000)

	if len(res.Radiators) != 1 || res.Radiators[0].Name != "port" {
		t.Fatalf("expected one port radiator, got %+v", res.Radiators)
	}
	peak := 0.0
	for _, v := range res.Radiators[0].VelocityMS {
		if v > peak {
			peak = v
		}
	}
	if peak <= 0 {
		t.Error("expected positive port air velocity")
	}

	// Port length must reproduce Fb when plugged back into the Helmholtz
	// formula with end corrections.
	lv := b.PortLengthM()
	if lv <= 0 {
		t.Fatalf("port length = %g m, want positive", lv)
	}
	leff := lv + 1.46*(b.PortDiaM/2)
	fbCheck := speedSound / (2 * math.Pi) * math.Sqrt(b.PortAreaM2()/(b.VbM3*leff))
	if math.Abs(fbCheck-b.FbHz)/b.FbHz > 1e-9 {
		t.Errorf("round-trip tuning = %g Hz, want %g Hz", fbCheck, b.FbHz)
	}
}

// --- Summary ----------------------------------------------------------------

func TestSummarize(t *testing.T) {
	d := testDriver(t, 30, 1/butterworth4A1)
	b := b4Box(d)
	res := simulate(t, d, b, 5, 2000)
	s := Summarize(d, b, Input{VoltageRMS: 2.83}, res)

	if s.FbHz == nil || *s.FbHz != 30 {
		t.Errorf("summary Fb = %v, want 30", s.FbHz)
	}
	if s.DetectedFbHz == nil || math.Abs(*s.DetectedFbHz-30)/30 > 0.01 {
		t.Errorf("detected Fb = %v, want ≈30", s.DetectedFbHz)
	}
	if s.Qtc != nil {
		t.Error("Qtc must not be set for a ported box")
	}
	if s.PortLengthMM == nil || *s.PortLengthMM <= 0 {
		t.Errorf("port length = %v, want positive", s.PortLengthMM)
	}
	if s.PeakPortVelocity == nil || *s.PeakPortVelocity <= 0 {
		t.Errorf("peak port velocity = %v, want positive", s.PeakPortVelocity)
	}

	sealed := SealedBox{VbM3: d.VasM3}
	resS := simulate(t, d, sealed, 5, 2000)
	ss := Summarize(d, sealed, Input{VoltageRMS: 2.83}, resS)
	if ss.Qtc == nil || ss.FcHz == nil {
		t.Fatal("sealed summary must include Qtc and Fc")
	}
	if ss.FbHz != nil {
		t.Error("Fb must not be set for a sealed box")
	}
}

// --- Driver completion -------------------------------------------------------

func TestDriverCompleteConsistency(t *testing.T) {
	d := Driver{FsHz: 37, Qes: 0.45, Qms: 3.5, VasM3: 0.024, ReOhm: 6.2, SdM2: 0.0137}
	if err := d.Complete(); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	// Round-trip: ωs² = 1/(Mms·Cms).
	omegaS := 2 * math.Pi * d.FsHz
	if got := 1 / math.Sqrt(d.MmsKg*d.CmsMPerN); math.Abs(got-omegaS)/omegaS > 1e-9 {
		t.Errorf("ωs round-trip = %g, want %g", got, omegaS)
	}
	// Qes round-trip: Qes = ωs·Mms·Re/Bl².
	if got := omegaS * d.MmsKg * d.ReOhm / (d.BlTM * d.BlTM); math.Abs(got-0.45) > 1e-9 {
		t.Errorf("Qes round-trip = %g, want 0.45", got)
	}

	bad := Driver{FsHz: 37, Qts: 0.9, Qes: 0.45, Qms: 3.5, VasM3: 0.024, ReOhm: 6.2, SdM2: 0.0137}
	if err := bad.Complete(); err == nil {
		t.Error("expected inconsistent Qts to be rejected")
	}

	missing := Driver{FsHz: 37}
	if err := missing.Complete(); err == nil {
		t.Error("expected missing parameters to be rejected")
	}
}

func TestLogSpace(t *testing.T) {
	g, err := LogSpace(10, 20000, 48)
	if err != nil {
		t.Fatal(err)
	}
	if g[0] != 10 || g[len(g)-1] != 20000 {
		t.Errorf("grid endpoints [%g, %g], want [10, 20000]", g[0], g[len(g)-1])
	}
	if math.Abs(g[48]/g[0]-2) > 1e-9 {
		t.Errorf("48 points should span one octave, got ratio %g", g[48]/g[0])
	}
	if _, err := LogSpace(100, 10, 48); err == nil {
		t.Error("expected error for inverted range")
	}
}
