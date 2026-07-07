package physics

import (
	"math"
)

// Summary carries the headline numbers for a simulated design. Pointer
// fields apply only to some box types.
type Summary struct {
	RefSPLdB float64 `json:"ref_spl_db"` // passband sensitivity at the sim drive level

	F3Hz     float64 `json:"f3_hz"`
	RippleDB float64 `json:"ripple_db"` // max SPL above the passband reference

	// Sealed only.
	Qtc  *float64 `json:"qtc,omitempty"`
	FcHz *float64 `json:"fc_hz,omitempty"`

	// Ported only.
	FbHz             *float64 `json:"fb_hz,omitempty"`
	PortLengthMM     *float64 `json:"port_length_mm,omitempty"`
	PeakPortVelocity *float64 `json:"peak_port_velocity_ms,omitempty"`
	DetectedFbHz     *float64 `json:"detected_fb_hz,omitempty"` // from the impedance minimum

	// Transmission line only.
	TLLengthMM           *float64 `json:"tl_length_mm,omitempty"`
	TLQuarterWaveHz      *float64 `json:"tl_quarter_wave_hz,omitempty"`
	PeakTerminusVelocity *float64 `json:"peak_terminus_velocity_ms,omitempty"`

	MaxSPLdBAtXmax    *float64 `json:"max_spl_db_at_xmax,omitempty"`
	PeakExcursionMM   float64  `json:"peak_excursion_mm"`
	ExcursionOverXmax bool     `json:"excursion_over_xmax"`
}

// peakRadiatorVelocity returns the peak air velocity of the named radiator,
// or nil if the result has no such radiator.
func peakRadiatorVelocity(res *Result, name string) *float64 {
	for _, rc := range res.Radiators {
		if rc.Name != name {
			continue
		}
		peak := 0.0
		for _, v := range rc.VelocityMS {
			if v > peak {
				peak = v
			}
		}
		return &peak
	}
	return nil
}

// RefSPL returns the passband ("mid-band mass-controlled") sensitivity in dB
// SPL at 1 m half-space for the given RMS drive voltage, ignoring Le:
// p = ρ₀·E·Bl·Sd / (2π·r·Re·Mms), frequency-independent.
func RefSPL(d Driver, voltageRMS float64) float64 {
	p := rho0 * voltageRMS * d.BlTM * d.SdM2 / (2 * math.Pi * refDistance * d.ReOhm * d.MmsKg)
	return 20 * math.Log10(p/pRef)
}

// F3 finds the lowest -3 dB frequency relative to refSPL: scanning down from
// the response maximum, the first crossing below refSPL-3, log-interpolated.
// Returns 0 if the response never reaches refSPL-3.
func F3(freqHz, spl []float64, refSPL float64) float64 {
	target := refSPL - 3
	// Start from the global maximum to be robust against peaking alignments.
	iMax := 0
	for i, v := range spl {
		if v > spl[iMax] {
			iMax = i
		}
	}
	if spl[iMax] < target {
		return 0
	}
	for i := iMax; i > 0; i-- {
		if spl[i-1] < target && spl[i] >= target {
			// Interpolate in log-frequency.
			t := (target - spl[i-1]) / (spl[i] - spl[i-1])
			return freqHz[i-1] * math.Pow(freqHz[i]/freqHz[i-1], t)
		}
	}
	return 0
}

// Ripple is the maximum SPL excess over the passband reference.
func Ripple(spl []float64, refSPL float64) float64 {
	max := 0.0
	for _, v := range spl {
		if v-refSPL > max {
			max = v - refSPL
		}
	}
	return max
}

// ImpedanceMinBetweenPeaks locates the local impedance minimum between the
// twin low-frequency peaks of a vented system — the classic way to read the
// box tuning Fb off an impedance sweep. Returns 0 if the shape isn't found.
func ImpedanceMinBetweenPeaks(freqHz, imp []float64) float64 {
	peaks := []int{}
	for i := 1; i < len(imp)-1; i++ {
		if imp[i] > imp[i-1] && imp[i] >= imp[i+1] {
			peaks = append(peaks, i)
		}
		if len(peaks) == 2 {
			break
		}
	}
	if len(peaks) < 2 {
		return 0
	}
	iMin := peaks[0]
	for i := peaks[0]; i <= peaks[1]; i++ {
		if imp[i] < imp[iMin] {
			iMin = i
		}
	}
	return freqHz[iMin]
}

// xmaxLimitedSPL returns the lowest excursion-limited SPL over the passband
// (f ≥ f3): at each frequency the drive may be scaled by Xmax/x(f), raising
// SPL by 20·log10 of that factor.
func xmaxLimitedSPL(res *Result, d Driver, f3 float64) float64 {
	limited := math.Inf(1)
	for i, f := range res.FreqHz {
		if f < f3 || d.XmaxM <= 0 || res.ExcursionM[i] <= 0 {
			continue
		}
		v := res.SPLdB[i] + 20*math.Log10(d.XmaxM/res.ExcursionM[i])
		if v < limited {
			limited = v
		}
	}
	if math.IsInf(limited, 1) {
		return 0
	}
	return limited
}

// Summarize assembles the Summary for a finished simulation.
func Summarize(d Driver, b BoxModel, in Input, res *Result) Summary {
	ref := RefSPL(d, in.VoltageRMS)
	f3 := F3(res.FreqHz, res.SPLdB, ref)
	s := Summary{
		RefSPLdB: ref,
		F3Hz:     f3,
		RippleDB: Ripple(res.SPLdB, ref),
	}

	peakX := 0.0
	for _, x := range res.ExcursionM {
		if x > peakX {
			peakX = x
		}
	}
	s.PeakExcursionMM = peakX * 1000
	s.ExcursionOverXmax = d.XmaxM > 0 && peakX > d.XmaxM
	if d.XmaxM > 0 {
		v := xmaxLimitedSPL(res, d, f3)
		if v != 0 {
			s.MaxSPLdBAtXmax = &v
		}
	}

	switch box := b.(type) {
	case SealedBox:
		qtc, fc := box.Qtc(d), box.Fc(d)
		s.Qtc, s.FcHz = &qtc, &fc
	case PortedBox:
		fb := box.FbHz
		s.FbHz = &fb
		lp := box.PortLengthM() * 1000
		s.PortLengthMM = &lp
		if fbDet := ImpedanceMinBetweenPeaks(res.FreqHz, res.ImpedanceOhm); fbDet > 0 {
			s.DetectedFbHz = &fbDet
		}
		s.PeakPortVelocity = peakRadiatorVelocity(res, "port")
	case TLBox:
		length := box.TotalLengthM() * 1000
		s.TLLengthMM = &length
		fq := box.QuarterWaveHz()
		s.TLQuarterWaveHz = &fq
		s.PeakTerminusVelocity = peakRadiatorVelocity(res, "terminus")
	}
	return s
}
