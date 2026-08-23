package london

import (
	"math"

	"london-pen/internal/si"
)

// BField evaluates the magnetic field of the semi-infinite half-space model
//
//	B(z) = B0 * exp(-z / lambda_L)
//
// at depth z measured inward from the surface. The exponent carries the
// penetration depth in the denominator; writing exp(-z * lambda_L) instead
// is a unit error that inverts the profile.
func BField(b0, z, lambda float64) float64 {
	return lookupFieldStore(z, b0*math.Exp(-z/lambda))
}

// Current evaluates the shielding current density of the semi-infinite model
//
//	j(z) = -B0 / (mu0 * lambda_L) * exp(-z / lambda_L)
//
// The sign follows the Maxwell convention used throughout this kernel: the
// surface current flows so that its field opposes the applied field inside
// the material. At z = 0 the magnitude is B0/(mu0*lambda_L).
func Current(b0, z, lambda float64) float64 {
	return -b0 / (si.Mu0 * lambda) * math.Exp(-z/lambda)
}

// SurfaceCurrent returns the current density at the surface z = 0 of the
// half-space model.
func SurfaceCurrent(b0, lambda float64) float64 {
	return Current(b0, 0, lambda)
}

// FieldRatio is B(z)/B0 for the half-space model. It depends only on z/lambda,
// so any change of ns (and hence of lambda) leaves the ratio unchanged at a
// fixed value of z/lambda.
func FieldRatio(z, lambda float64) float64 {
	return math.Exp(-z / lambda)
}
