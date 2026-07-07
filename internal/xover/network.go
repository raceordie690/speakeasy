// Package xover simulates passive crossover networks: ladder filters of
// R/L/C branches evaluated as cascaded ABCD two-ports terminated in the
// driver's complex impedance. Pure computation, no I/O.
package xover

import (
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
)

// ElementKind identifies a passive component.
type ElementKind string

const (
	Resistor  ElementKind = "resistor"
	Inductor  ElementKind = "inductor"
	Capacitor ElementKind = "capacitor"
)

// Element is one component. Value is SI (Ω, H, F).
type Element struct {
	Kind  ElementKind `json:"kind"`
	Value float64     `json:"value"`
}

// Stage is one ladder rung: a branch of series-connected elements placed
// either in line with the signal (series) or across it to ground (shunt).
type Stage struct {
	Shunt    bool      `json:"shunt"`
	Elements []Element `json:"elements"`
}

// Network is a ladder filter, amplifier side first.
type Network struct {
	Stages []Stage `json:"stages"`
}

// Validate rejects empty branches and non-positive values.
func (n Network) Validate() error {
	if len(n.Stages) > 16 {
		return fmt.Errorf("at most 16 stages supported")
	}
	for i, s := range n.Stages {
		if len(s.Elements) == 0 || len(s.Elements) > 4 {
			return fmt.Errorf("stage %d must have 1 to 4 elements", i+1)
		}
		for _, e := range s.Elements {
			switch e.Kind {
			case Resistor, Inductor, Capacitor:
			default:
				return fmt.Errorf("stage %d: unknown element kind %q", i+1, e.Kind)
			}
			if e.Value <= 0 || math.IsNaN(e.Value) || math.IsInf(e.Value, 0) {
				return fmt.Errorf("stage %d: %s value must be positive", i+1, e.Kind)
			}
		}
	}
	return nil
}

// branchZ is the impedance of series-connected elements at ω.
func branchZ(omega float64, els []Element) complex128 {
	z := complex(0, 0)
	for _, e := range els {
		switch e.Kind {
		case Resistor:
			z += complex(e.Value, 0)
		case Inductor:
			z += complex(0, omega*e.Value)
		case Capacitor:
			z += complex(0, -1/(omega*e.Value))
		}
	}
	return z
}

// abcd is the network's cascade matrix at ω.
func (n Network) abcd(omega float64) (a, b, c, d complex128) {
	a, b, c, d = 1, 0, 0, 1
	for _, s := range n.Stages {
		z := branchZ(omega, s.Elements)
		if s.Shunt {
			// [[1,0],[1/Z,1]]
			y := 1 / z
			a += b * y
			c += d * y
		} else {
			// [[1,Z],[0,1]]
			b += a * z
			d += c * z
		}
	}
	return
}

// Transfer is the voltage ratio V_load/V_source for the network terminated
// by zLoad, driven from an ideal voltage source.
func (n Network) Transfer(omega float64, zLoad complex128) complex128 {
	a, b, _, _ := n.abcd(omega)
	return zLoad / (a*zLoad + b)
}

// InputImpedance is the load the amplifier sees through the network.
func (n Network) InputImpedance(omega float64, zLoad complex128) complex128 {
	a, b, c, d := n.abcd(omega)
	return (a*zLoad + b) / (c*zLoad + d)
}

// ParseNetwork decodes the wire form, where values use component-friendly
// units: resistors in Ω, inductors in mH, capacitors in µF.
func ParseNetwork(raw json.RawMessage) (Network, error) {
	var wire struct {
		Stages []struct {
			Shunt    bool `json:"shunt"`
			Elements []struct {
				Kind     ElementKind `json:"kind"`
				ValueMH  float64     `json:"value_mh"`
				ValueUF  float64     `json:"value_uf"`
				ValueOhm float64     `json:"value_ohm"`
			} `json:"elements"`
		} `json:"stages"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return Network{}, fmt.Errorf("invalid network: %w", err)
	}
	var n Network
	for _, s := range wire.Stages {
		stage := Stage{Shunt: s.Shunt}
		for _, e := range s.Elements {
			el := Element{Kind: e.Kind}
			switch e.Kind {
			case Inductor:
				el.Value = e.ValueMH / 1000
			case Capacitor:
				el.Value = e.ValueUF / 1e6
			case Resistor:
				el.Value = e.ValueOhm
			}
			stage.Elements = append(stage.Elements, el)
		}
		n.Stages = append(n.Stages, stage)
	}
	return n, n.Validate()
}

// phase in degrees of a complex value.
func phaseDeg(v complex128) float64 { return cmplx.Phase(v) * 180 / math.Pi }
