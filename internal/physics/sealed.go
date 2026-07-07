package physics

import (
	"encoding/json"
	"fmt"
	"math"
)

// SealedBox is a closed enclosure of net internal volume Vb.
type SealedBox struct {
	VbM3 float64
	// Qa models box absorption losses at the system resonance; <= 0 disables
	// (lossless box), which is also what published alignments assume.
	Qa float64
}

func init() {
	registerBox(KindSealed, func(raw json.RawMessage) (BoxModel, error) {
		var spec struct {
			VbL float64  `json:"vb_l"`
			Qa  *float64 `json:"qa"`
		}
		if err := json.Unmarshal(raw, &spec); err != nil {
			return nil, fmt.Errorf("invalid sealed box spec: %w", err)
		}
		b := SealedBox{VbM3: spec.VbL / 1000}
		if spec.Qa != nil {
			b.Qa = *spec.Qa
		}
		return b, nil
	})
}

func (b SealedBox) Kind() BoxKind { return KindSealed }

func (b SealedBox) Validate(d Driver) error {
	if b.VbM3 <= 0 {
		return FieldErrors{{"vb_l", "box volume must be positive"}}
	}
	return nil
}

// Alpha is the compliance ratio Vas/Vb.
func (b SealedBox) Alpha(d Driver) float64 { return d.VasM3 / b.VbM3 }

// Fc is the closed-box system resonance Fs·√(1+α).
func (b SealedBox) Fc(d Driver) float64 { return d.FsHz * math.Sqrt(1+b.Alpha(d)) }

// Qtc is the closed-box total system Q, Qts·√(1+α) (lossless box).
func (b SealedBox) Qtc(d Driver) float64 { return d.Qts * math.Sqrt(1+b.Alpha(d)) }

func (b SealedBox) Load(omega float64, d Driver) BoxLoad {
	cab := b.VbM3 / (rho0 * speedSound * speedSound)
	zab := complex(0, -1/(omega*cab)) // 1/(jωCab)
	if b.Qa > 0 {
		omegaC := 2 * math.Pi * b.Fc(d)
		zab += complex(1/(omegaC*cab*b.Qa), 0)
	}
	return BoxLoad{Zab: zab}
}
