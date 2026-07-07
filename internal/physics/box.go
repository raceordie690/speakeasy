package physics

import (
	"encoding/json"
	"fmt"
	"sort"
)

// BoxKind identifies an enclosure type.
type BoxKind string

const (
	KindSealed BoxKind = "sealed"
	KindPorted BoxKind = "ported"
	// KindTL BoxKind = "tl" — transmission line, arrives in M2.
)

// Radiator is an auxiliary sound source of the box (a port, a TL terminus).
type Radiator struct {
	Name string
	// URatio is the radiator's outward volume velocity relative to the cone's
	// outward volume velocity, phased so that the total radiated volume
	// velocity is Uc·(1 + Σ URatio).
	URatio complex128
	// AreaM2 is the radiating aperture area; used to derive air velocity.
	AreaM2 float64
}

// BoxLoad is the acoustic effect of the enclosure at one frequency.
type BoxLoad struct {
	// Zab is the acoustic impedance (Pa·s/m³) the box presents to the rear
	// of the cone; it adds Sd²·Zab to the mechanical impedance.
	Zab       complex128
	Radiators []Radiator
}

// BoxModel is implemented by each enclosure type. Implementations must be
// pure: no state mutation inside Load.
type BoxModel interface {
	Kind() BoxKind
	// Validate checks the box parameters against the driver.
	Validate(d Driver) error
	// Load returns the acoustic load at angular frequency omega.
	Load(omega float64, d Driver) BoxLoad
}

// boxParser turns raw JSON (the BoxSpec discriminated union) into a BoxModel.
type boxParser func(raw json.RawMessage) (BoxModel, error)

var boxRegistry = map[BoxKind]boxParser{}

func registerBox(kind BoxKind, parse boxParser) { boxRegistry[kind] = parse }

// ParseBoxSpec decodes a BoxSpec JSON union ({"type": "sealed"|"ported", ...})
// into the concrete BoxModel registered for that type.
func ParseBoxSpec(raw json.RawMessage) (BoxModel, error) {
	var head struct {
		Type BoxKind `json:"type"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return nil, fmt.Errorf("invalid box spec: %w", err)
	}
	parse, ok := boxRegistry[head.Type]
	if !ok {
		return nil, fmt.Errorf("unknown box type %q (known: %v)", head.Type, knownBoxKinds())
	}
	return parse(raw)
}

func knownBoxKinds() []string {
	kinds := make([]string, 0, len(boxRegistry))
	for k := range boxRegistry {
		kinds = append(kinds, string(k))
	}
	sort.Strings(kinds)
	return kinds
}
