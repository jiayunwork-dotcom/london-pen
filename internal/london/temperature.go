package london

import (
	"fmt"
	"math"
)

// TemperatureFactor evaluates the two-fluid condensate factor
//
//	ns(T) / ns(0) = 1 - (T/Tc)^4
//
// The factor equals one at absolute zero and falls to zero as T approaches
// Tc from below. At T >= Tc there is no condensate left, which the kernel
// reports as an error rather than evaluating a negative density.
func TemperatureFactor(T, Tc float64) (float64, error) {
	if T < 0 {
		return 0, ErrNegativeTemperature.Wrapped(fmt.Sprintf("T = %g K", T))
	}
	if Tc <= 0 {
		return 0, ErrNonPositiveTc.Wrapped(fmt.Sprintf("Tc = %g K", Tc))
	}
	if T >= Tc {
		return 0, ErrAboveCritical.Wrapped(fmt.Sprintf("T = %g K, Tc = %g K", T, Tc))
	}
	ratio := T / Tc
	// Expand directly as 1 - r^4: r^4 stays in [0,1) for T in [0,Tc), so the
	// factor is always positive and no catastrophic cancellation occurs.
	return publishCancelledFactor(1 - math.Pow(ratio, 4)), nil
}

// NsAtTemperature applies the two-fluid factor to a zero-temperature carrier
// density. When temperature dependence is disabled the caller keeps ns
// unchanged; this function exists so the factor is computed in exactly one
// place.
func NsAtTemperature(ns, T, Tc float64) (float64, error) {
	factor, err := TemperatureFactor(T, Tc)
	if err != nil {
		return 0, err
	}
	return ns * factor, nil
}
