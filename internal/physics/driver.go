package physics

import (
	"math"
)

// Driver holds Thiele/Small parameters in SI units. The minimal set a user
// must supply is Fs, Qes, Qms, Vas, Re, Sd; Complete derives the rest.
type Driver struct {
	FsHz  float64 // free-air resonance (Hz)
	Qts   float64 // total Q (derived if zero)
	Qes   float64 // electrical Q
	Qms   float64 // mechanical Q
	VasM3 float64 // equivalent compliance volume (m³)
	ReOhm float64 // DC voice-coil resistance (Ω)
	LeH   float64 // voice-coil inductance (H); may be zero
	SdM2  float64 // effective piston area (m²)
	XmaxM float64 // linear excursion limit, one-way (m); may be zero

	// Derived electromechanical parameters (filled by Complete).
	BlTM      float64 // force factor (T·m)
	MmsKg     float64 // moving mass incl. air load (kg)
	CmsMPerN  float64 // suspension compliance (m/N)
	RmsNSPerM float64 // mechanical resistance (N·s/m)
}

// FieldError describes a validation failure on a specific parameter.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e FieldError) Error() string { return e.Field + ": " + e.Message }

// FieldErrors aggregates validation failures.
type FieldErrors []FieldError

func (e FieldErrors) Error() string {
	if len(e) == 0 {
		return "no errors"
	}
	s := e[0].Error()
	for _, err := range e[1:] {
		s += "; " + err.Error()
	}
	return s
}

// Complete validates the supplied parameters and derives Qts, Cms, Mms, Rms
// and Bl from the minimal set. It returns FieldErrors when inputs are
// missing, out of range, or mutually inconsistent.
func (d *Driver) Complete() error {
	var errs FieldErrors
	pos := func(field string, v float64) {
		if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			errs = append(errs, FieldError{field, "must be a positive number"})
		}
	}
	pos("fs_hz", d.FsHz)
	pos("qes", d.Qes)
	pos("qms", d.Qms)
	pos("vas_l", d.VasM3)
	pos("re_ohm", d.ReOhm)
	pos("sd_cm2", d.SdM2)
	if d.LeH < 0 {
		errs = append(errs, FieldError{"le_mh", "must not be negative"})
	}
	if d.XmaxM < 0 {
		errs = append(errs, FieldError{"xmax_mm", "must not be negative"})
	}
	if len(errs) > 0 {
		return errs
	}

	qtsDerived := d.Qes * d.Qms / (d.Qes + d.Qms)
	if d.Qts == 0 {
		d.Qts = qtsDerived
	} else if math.Abs(d.Qts-qtsDerived)/qtsDerived > 0.05 {
		return FieldErrors{{"qts", "inconsistent with qes and qms (1/qts should equal 1/qes + 1/qms)"}}
	}

	omegaS := 2 * math.Pi * d.FsHz
	d.CmsMPerN = d.VasM3 / (rho0 * speedSound * speedSound * d.SdM2 * d.SdM2)
	d.MmsKg = 1 / (omegaS * omegaS * d.CmsMPerN)
	d.RmsNSPerM = omegaS * d.MmsKg / d.Qms
	d.BlTM = math.Sqrt(omegaS * d.MmsKg * d.ReOhm / d.Qes)
	return nil
}
