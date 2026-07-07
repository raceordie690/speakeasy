package physics

import (
	"fmt"
	"math"
)

// LogSpace returns a log-spaced frequency grid from minHz to maxHz inclusive,
// with pointsPerOctave points per octave.
func LogSpace(minHz, maxHz float64, pointsPerOctave int) ([]float64, error) {
	if minHz <= 0 || maxHz <= minHz {
		return nil, fmt.Errorf("invalid frequency range [%g, %g]", minHz, maxHz)
	}
	if pointsPerOctave < 1 || pointsPerOctave > 512 {
		return nil, fmt.Errorf("points per octave must be in [1, 512], got %d", pointsPerOctave)
	}
	octaves := math.Log2(maxHz / minHz)
	n := int(math.Ceil(octaves*float64(pointsPerOctave))) + 1
	grid := make([]float64, n)
	for i := 0; i < n; i++ {
		grid[i] = minHz * math.Exp2(float64(i)/float64(pointsPerOctave))
	}
	// Clamp the final point to maxHz so the range is exactly honored.
	if grid[n-1] > maxHz {
		grid[n-1] = maxHz
	}
	return grid, nil
}
