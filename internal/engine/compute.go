package engine

import (
	"fmt"

	"london-pen/internal/london"
)

// RunProfile translates a validated profile into a kernel input and computes
// the London profile. When the profile carries no depth list, the default
// grid (0, 0.5, 1, 2, 5 lambda_L) is resolved after lambda is known, so the
// report always sweeps from the surface out to five penetration depths.
func RunProfile(p *Profile) (*london.Output, error) {
	in, err := ToInput(p)
	if err != nil {
		return nil, err
	}
	return london.Compute(in)
}

// ResolveRelativeDepths converts the default depth grid (multiples of
// lambda) into metres once lambda is known. It is exported separately so the
// report layer can label the grid as relative in the output.
func ResolveRelativeDepths(lambda float64) ([]float64, error) {
	if lambda <= 0 {
		return nil, fmt.Errorf("cannot build relative depth grid for lambda_L = %g m", lambda)
	}
	grid := DefaultDepths()
	out := make([]float64, len(grid))
	for i, mult := range grid {
		out[i] = mult * lambda
	}
	return out, nil
}
