package engine

import (
	"london-pen/internal/london"
)

// This file holds the small helper surface the CLI needs but which does not
// belong to the report layout: deriving an Input from a Profile is split from
// running it so tests can exercise each step independently.

// ToInput converts a validated profile into the kernel input, resolving the
// default relative depth grid first. It mirrors RunProfile's construction
// but is exported for tests that want to inspect the exact Input handed to
// the kernel.
func ToInput(p *Profile) (london.Input, error) {
	base := london.Input{
		Ns:        p.NsValue(),
		Mass:      p.MassValue(),
		B0:        *p.B0,
		HasB0:     true,
		Thickness: 0,
	}
	if p.Thickness != nil {
		base.Thickness = *p.Thickness
	}
	if p.T != nil {
		base.HasT = true
		base.T = *p.T
		base.Tc = *p.Tc
	}
	if len(p.Depths) > 0 {
		base.Depths = append([]float64(nil), p.Depths...)
		return base, nil
	}
	prelim, err := london.Compute(base)
	if err != nil {
		return london.Input{}, err
	}
	depths, err := ResolveRelativeDepths(prelim.Lambda)
	if err != nil {
		return london.Input{}, err
	}
	base.Depths = depths
	return base, nil
}
