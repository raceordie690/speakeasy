package physics

import (
	"math"
	"testing"
)

func TestSuggestSealed(t *testing.T) {
	d := testDriver(t, 30, 0.5)
	got := SuggestSealed(d)
	// Qts=0.5 reaches all three targets; check the closed-form volumes.
	if len(got) != 3 {
		t.Fatalf("got %d suggestions, want 3: %+v", len(got), got)
	}
	bessel := got[0].Box.(SealedBox)
	alphaBessel := math.Pow(0.577/0.5, 2) - 1
	if math.Abs(bessel.VbM3-d.VasM3/alphaBessel)/bessel.VbM3 > 1e-6 {
		t.Errorf("Bessel Vb = %g, want Vas/α = %g", bessel.VbM3, d.VasM3/alphaBessel)
	}
	butter := got[1].Box.(SealedBox)
	if math.Abs(butter.VbM3-d.VasM3)/d.VasM3 > 1e-6 {
		t.Errorf("Butterworth Vb = %g, want Vas = %g", butter.VbM3, d.VasM3)
	}
	cheb := got[2].Box.(SealedBox)
	if math.Abs(cheb.VbM3-d.VasM3/3)/d.VasM3 > 1e-6 {
		t.Errorf("Chebyshev Vb = %g, want Vas/3", cheb.VbM3)
	}

	// A high-Qts driver gets no sealed suggestions below its own Qtc floor.
	dHigh := testDriver(t, 30, 1.2)
	if got := SuggestSealed(dHigh); len(got) != 0 {
		t.Errorf("Qts=1.2 driver should get no sealed alignment suggestions, got %+v", got)
	}
}

func TestSuggestPortedFindsB4Neighborhood(t *testing.T) {
	// For the exact B4 driver the flat search must land near the analytic
	// alignment: Vb ≈ Vas/√2, Fb ≈ Fs (within grid resolution + Ql=7 losses).
	d := testDriver(t, 30, 1/butterworth4A1)
	got := SuggestPorted(d)
	if len(got) == 0 {
		t.Fatal("no ported suggestions for a classic B4 driver")
	}
	flat := got[0].Box.(PortedBox)
	wantVb := d.VasM3 / math.Sqrt2
	if flat.VbM3 < wantVb*0.6 || flat.VbM3 > wantVb*1.8 {
		t.Errorf("flat Vb = %.1f L, want near %.1f L", flat.VbM3*1000, wantVb*1000)
	}
	if flat.FbHz < d.FsHz*0.8 || flat.FbHz > d.FsHz*1.2 {
		t.Errorf("flat Fb = %.1f Hz, want near Fs = %.1f Hz", flat.FbHz, d.FsHz)
	}

	// The suggestion must actually be flat and extended when re-simulated.
	res := simulate(t, d, flat, 10, 1000)
	ref := RefSPL(d, 2.83)
	if r := Ripple(res.SPLdB, ref); r > 0.35 {
		t.Errorf("flat suggestion ripple = %.2f dB", r)
	}
	if f3 := F3(res.FreqHz, res.SPLdB, ref); f3 > d.FsHz*1.2 {
		t.Errorf("flat suggestion F3 = %.1f Hz, want ≤ 1.2×Fs", f3)
	}
}
