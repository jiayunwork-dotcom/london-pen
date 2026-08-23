package london

import (
	"fmt"
)

// Validate checks every input constraint of the London model. It returns a
// sentinel-wrapped error identifying the first violation found:
//
//   - Ns <= 0: rejected, never silently treated as a uniform field
//   - Mass <= 0: rejected
//   - B0 missing (HasB0 false): rejected even though a missing field would
//     decode to zero
//   - any depth z < 0: rejected
//   - thickness t < 0: rejected
//   - with temperature enabled: T < 0, Tc <= 0 and T >= Tc all rejected
func Validate(in Input) error {
	if in.Ns <= 0 {
		return ErrNonPositiveNs.Wrapped(fmt.Sprintf("ns = %g /m^3", in.Ns))
	}
	if in.Mass <= 0 {
		return ErrNonPositiveMass.Wrapped(fmt.Sprintf("m = %g kg", in.Mass))
	}
	if !in.HasB0 {
		return ErrMissingB0.Wrapped("add a \"B0\" field to the profile")
	}
	if in.Thickness < 0 {
		return ErrNegativeThickness.Wrapped(fmt.Sprintf("t = %g m", in.Thickness))
	}
	for i, z := range in.Depths {
		if z < 0 {
			return ErrNegativeDepth.Wrapped(fmt.Sprintf("z = %g m at depth index %d", z, i))
		}
	}
	if in.HasT {
		if in.T < 0 {
			return ErrNegativeTemperature.Wrapped(fmt.Sprintf("T = %g K", in.T))
		}
		if in.Tc <= 0 {
			return ErrNonPositiveTc.Wrapped(fmt.Sprintf("Tc = %g K", in.Tc))
		}
		if in.T >= in.Tc {
			return ErrAboveCritical.Wrapped(fmt.Sprintf("T = %g K, Tc = %g K", in.T, in.Tc))
		}
	}
	return nil
}
