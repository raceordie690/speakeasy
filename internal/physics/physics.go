// Package physics implements lumped-element frequency-domain simulation of
// loudspeaker drivers in enclosures (Thiele/Small modeling). It is pure
// computation: no I/O, no database, no HTTP.
//
// Conventions: SI units throughout (m, kg, s, m³, H, T·m). Voltages are RMS.
// Far-field SPL is half-space (2π) at 1 m.
package physics

const (
	// Air density (kg/m³) and speed of sound (m/s) at ~20 °C.
	rho0       = 1.184
	speedSound = 345.0

	// Reference pressure for SPL (Pa).
	pRef = 20e-6

	// Far-field reference distance (m).
	refDistance = 1.0
)
