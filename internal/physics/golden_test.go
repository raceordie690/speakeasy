package physics

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"path/filepath"
	"testing"
)

var updateGolden = flag.Bool("update", false, "rewrite golden files")

type goldenCurves struct {
	FreqHz       []float64 `json:"freq_hz"`
	SPLdB        []float64 `json:"spl_db"`
	ImpedanceOhm []float64 `json:"impedance_ohm"`
	ExcursionM   []float64 `json:"excursion_m"`
	GroupDelayS  []float64 `json:"group_delay_s"`
}

// TestGoldenCurves freezes full simulation curves for one sealed and one
// ported design. Comparison is tolerance-based (1e-9 relative), not
// byte-based, so cosmetic refactors don't churn the files while real
// numeric regressions fail loudly.
func TestGoldenCurves(t *testing.T) {
	d := testDriver(t, 30, 0.4)
	cases := []struct {
		name string
		box  BoxModel
	}{
		{"sealed_40l", SealedBox{VbM3: 0.040}},
		{"ported_55l_28hz_ql7", PortedBox{VbM3: 0.055, FbHz: 28, PortDiaM: 0.075, PortCount: 1, Ql: 7}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := simulate(t, d, tc.box, 10, 2000)
			got := goldenCurves{
				FreqHz:       res.FreqHz,
				SPLdB:        res.SPLdB,
				ImpedanceOhm: res.ImpedanceOhm,
				ExcursionM:   res.ExcursionM,
				GroupDelayS:  res.GroupDelayS,
			}
			path := filepath.Join("testdata", tc.name+".golden.json")
			if *updateGolden {
				buf, err := json.MarshalIndent(got, "", " ")
				if err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll("testdata", 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, buf, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			buf, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read golden (run with -update to regenerate): %v", err)
			}
			var want goldenCurves
			if err := json.Unmarshal(buf, &want); err != nil {
				t.Fatal(err)
			}
			compareSeries(t, "freq_hz", got.FreqHz, want.FreqHz)
			compareSeries(t, "spl_db", got.SPLdB, want.SPLdB)
			compareSeries(t, "impedance_ohm", got.ImpedanceOhm, want.ImpedanceOhm)
			compareSeries(t, "excursion_m", got.ExcursionM, want.ExcursionM)
			compareSeries(t, "group_delay_s", got.GroupDelayS, want.GroupDelayS)
		})
	}
}

func compareSeries(t *testing.T, name string, got, want []float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: length %d, want %d", name, len(got), len(want))
	}
	for i := range got {
		diff := math.Abs(got[i] - want[i])
		scale := math.Max(math.Abs(want[i]), 1e-12)
		if diff/scale > 1e-9 {
			t.Fatalf("%s[%d] = %g, want %g", name, i, got[i], want[i])
		}
	}
}
