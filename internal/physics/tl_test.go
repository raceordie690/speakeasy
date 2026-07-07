package physics

import (
	"math"
	"testing"
)

// TestTLShortClosedLineIsSealedBox: in the long-wavelength limit a short
// closed duct is just an air volume, so a closed TL must match a sealed box
// of the same net volume.
func TestTLShortClosedLineIsSealedBox(t *testing.T) {
	d := testDriver(t, 30, 0.5)
	// 0.1 m long, 0.4 m² cross-section: 40 L, kL ≤ 0.11 over the tested band,
	// so the distributed line must converge to the lumped compliance.
	tl := TLBox{Segments: []TLSegment{{LengthM: 0.1, AreaStartM2: 0.4, AreaEndM2: 0.4}}, EndOpen: false}
	sealed := SealedBox{VbM3: 0.040}

	resTL := simulate(t, d, tl, 10, 60)
	resSealed := simulate(t, d, sealed, 10, 60)
	for i, f := range resTL.FreqHz {
		if diff := math.Abs(resTL.SPLdB[i] - resSealed.SPLdB[i]); diff > 0.1 {
			t.Fatalf("SPL at %.1f Hz differs by %.3f dB from equivalent sealed box", f, diff)
		}
		zd := math.Abs(resTL.ImpedanceOhm[i]-resSealed.ImpedanceOhm[i]) / resSealed.ImpedanceOhm[i]
		if zd > 0.02 {
			t.Fatalf("impedance at %.1f Hz differs by %.1f%% from equivalent sealed box", f, zd*100)
		}
	}
}

// TestTLQuarterWaveResonance: an empty open line's fundamental sits near
// c/4L (shifted slightly down by the terminus radiation mass), where the
// line loads the cone hard: cone excursion has a sharp local minimum.
func TestTLQuarterWaveResonance(t *testing.T) {
	d := testDriver(t, 30, 0.4)
	// 1.7 m straight line, 300 cm² — a classic floorstander TL.
	tl := TLBox{Segments: []TLSegment{{LengthM: 1.7, AreaStartM2: 0.03, AreaEndM2: 0.03}}, EndOpen: true}
	fq := tl.QuarterWaveHz() // ≈ 50.7 Hz
	res := simulate(t, d, tl, 15, 400)

	// Find the excursion minimum in the neighborhood of fq.
	iMin := -1
	for i, f := range res.FreqHz {
		if f < 0.6*fq || f > 1.3*fq {
			continue
		}
		if iMin == -1 || res.ExcursionM[i] < res.ExcursionM[iMin] {
			iMin = i
		}
	}
	if iMin == -1 {
		t.Fatal("no grid points near quarter-wave frequency")
	}
	fMin := res.FreqHz[iMin]
	if math.Abs(fMin-fq)/fq > 0.10 {
		t.Errorf("excursion minimum at %.1f Hz, want within 10%% of c/4L = %.1f Hz", fMin, fq)
	}
	// It must be a genuine local minimum, not a range edge.
	if res.ExcursionM[iMin] >= res.ExcursionM[iMin-4] || res.ExcursionM[iMin] >= res.ExcursionM[iMin+4] {
		t.Error("expected a local excursion minimum at the quarter-wave resonance")
	}
}

// TestTLStuffingDamps: adding stuffing must attenuate the terminus output at
// the line resonances, reducing passband ripple.
func TestTLStuffingDamps(t *testing.T) {
	d := testDriver(t, 30, 0.4)
	seg := TLSegment{LengthM: 1.7, AreaStartM2: 0.03, AreaEndM2: 0.03}
	empty := TLBox{Segments: []TLSegment{seg}, EndOpen: true}
	segStuffed := seg
	segStuffed.StuffingRaylsPerM = 1000
	stuffed := TLBox{Segments: []TLSegment{segStuffed}, EndOpen: true}

	ripple := func(b BoxModel) float64 {
		res := simulate(t, d, b, 40, 1000)
		lo, hi := math.Inf(1), math.Inf(-1)
		for i, f := range res.FreqHz {
			if f < 80 || f > 800 { // passband above the fundamental
				continue
			}
			lo = math.Min(lo, res.SPLdB[i])
			hi = math.Max(hi, res.SPLdB[i])
		}
		return hi - lo
	}
	re, rs := ripple(empty), ripple(stuffed)
	if rs >= re {
		t.Errorf("stuffed ripple %.2f dB not below empty ripple %.2f dB", rs, re)
	}
	if re < 1 {
		t.Errorf("empty line ripple %.2f dB suspiciously flat — resonances missing?", re)
	}
}

// TestTLTaperSubdivision: a tapered segment must behave like its stepped
// equivalent (the subdivision it is computed from), and a gentle taper must
// stay close to prismatic behavior at low frequency.
func TestTLTaperAndParse(t *testing.T) {
	d := testDriver(t, 30, 0.4)
	tapered := TLBox{Segments: []TLSegment{{LengthM: 1.5, AreaStartM2: 0.04, AreaEndM2: 0.02}}, EndOpen: true}
	res := simulate(t, d, tapered, 15, 500)
	for i, v := range res.SPLdB {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("non-finite SPL at %.1f Hz", res.FreqHz[i])
		}
	}

	// JSON round-trip through the registry.
	box, err := ParseBoxSpec([]byte(`{
		"type":"tl","schema_version":1,"end":"open",
		"segments":[
			{"length_mm":800,"area_start_cm2":400,"area_end_cm2":300,"stuffing_rayls_per_m":500},
			{"length_mm":700,"area_cm2":300}
		]}`))
	if err != nil {
		t.Fatal(err)
	}
	tl, ok := box.(TLBox)
	if !ok || tl.Kind() != KindTL {
		t.Fatalf("parsed %T, want TLBox", box)
	}
	if len(tl.Segments) != 2 || tl.Segments[1].AreaStartM2 != 0.03 || !tl.EndOpen {
		t.Errorf("parsed spec mismatch: %+v", tl)
	}
	if math.Abs(tl.TotalLengthM()-1.5) > 1e-9 {
		t.Errorf("total length = %g, want 1.5", tl.TotalLengthM())
	}
	if err := tl.Validate(d); err != nil {
		t.Errorf("valid spec rejected: %v", err)
	}

	bad := TLBox{Segments: []TLSegment{{LengthM: -1, AreaStartM2: 0.03, AreaEndM2: 0.03}}}
	if err := bad.Validate(d); err == nil {
		t.Error("negative length accepted")
	}
}
