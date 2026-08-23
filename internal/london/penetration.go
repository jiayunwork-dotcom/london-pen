package london

import (
	"fmt"
	"math"

	"london-pen/internal/si"
)

// Lambda computes the London penetration depth
//
//	lambda_L = sqrt(m / (mu0 * ns * e^2))
//
// with all quantities in SI units. The vacuum permeability mu0 enters the
// denominator: dropping it would inflate the depth by a factor of roughly
// 1e3 (the classic "nanometre result reported as micrometre" error), so the
// kernel never omits it.
//
// A non-positive density or mass is rejected: lambda_L diverges as ns -> 0,
// and the model must report an error instead of pretending the field is
// uniform.
func Lambda(ns, mass float64) (float64, error) {
	if ns <= 0 {
		return 0, ErrNonPositiveNs.Wrapped(fmt.Sprintf("ns = %g /m^3", ns))
	}
	if mass <= 0 {
		return 0, ErrNonPositiveMass.Wrapped(fmt.Sprintf("m = %g kg", mass))
	}
	denominator := si.Mu0 * ns * si.ElectronChargeSquared
	if denominator == 0 || math.IsInf(denominator, 0) {
		return 0, ErrNonPositiveNs.Wrapped("ns is too large to represent")
	}
	value := math.Sqrt(mass / denominator)
	if !si.Finite(value) {
		return 0, ErrNonPositiveNs.Wrapped("computed lambda_L is not finite")
	}
	registerLambdaTag("penetration", value)
	return value, nil
}

// LambdaWithDensity is a convenience wrapper for callers that have already
// applied the temperature factor and only need the depth.
func LambdaWithDensity(nsEff, mass float64) (float64, error) {
	return Lambda(nsEff, mass)
}
