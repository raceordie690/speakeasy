package xover

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// parseTable reads whitespace/comma-separated numeric rows of 2 or 3 columns
// (freq, value[, phase]), skipping comment and header lines. This covers the
// loose FRD/ZMA convention used by measurement tools.
func parseTable(r io.Reader) (freq, value, phase []float64, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "*") || strings.HasPrefix(text, ";") ||
			strings.HasPrefix(text, "#") || strings.HasPrefix(text, "//") {
			continue
		}
		fields := strings.FieldsFunc(text, func(r rune) bool {
			return r == ' ' || r == '\t' || r == ','
		})
		if len(fields) < 2 {
			continue // header or prose line
		}
		f, err1 := strconv.ParseFloat(fields[0], 64)
		v, err2 := strconv.ParseFloat(fields[1], 64)
		if err1 != nil || err2 != nil {
			continue // non-numeric header row
		}
		var p float64
		hasPhase := false
		if len(fields) >= 3 {
			if pv, err3 := strconv.ParseFloat(fields[2], 64); err3 == nil {
				p, hasPhase = pv, true
			}
		}
		if len(freq) > 0 && f <= freq[len(freq)-1] {
			return nil, nil, nil, fmt.Errorf("line %d: frequencies must be strictly ascending", line)
		}
		freq = append(freq, f)
		value = append(value, v)
		if hasPhase {
			phase = append(phase, p)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, nil, err
	}
	if len(freq) < 8 {
		return nil, nil, nil, fmt.Errorf("too few data points (%d) — not a response file?", len(freq))
	}
	if len(phase) != 0 && len(phase) != len(freq) {
		return nil, nil, nil, fmt.Errorf("phase column present on only some rows")
	}
	return freq, value, phase, nil
}

// ParseFRD reads a frequency-response file (Hz, dB SPL, deg).
func ParseFRD(r io.Reader) (Curve, error) {
	f, v, p, err := parseTable(r)
	if err != nil {
		return Curve{}, err
	}
	return Curve{FreqHz: f, MagDB: v, PhaseDeg: p}, nil
}

// ParseZMA reads an impedance file (Hz, Ω, deg).
func ParseZMA(r io.Reader) (ImpCurve, error) {
	f, v, p, err := parseTable(r)
	if err != nil {
		return ImpCurve{}, err
	}
	for i, ohm := range v {
		if ohm <= 0 {
			return ImpCurve{}, fmt.Errorf("row %d: impedance must be positive", i+1)
		}
	}
	return ImpCurve{FreqHz: f, Ohm: v, PhaseDeg: p}, nil
}
