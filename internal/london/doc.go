// Package london implements the London penetration kernel for a
// superconductor. Given the superconducting electron density ns, the
// effective carrier mass m and the surface field B0 parallel to the surface,
// it computes the penetration depth
//
//	lambda_L = sqrt(m / (mu0 * ns * e^2))
//
// together with the one-dimensional half-space profiles
//
//	B(z) = B0 * exp(-z / lambda_L)
//	j(z) = -B0 / (mu0 * lambda_L) * exp(-z / lambda_L)
//
// which are the solutions of the London equation d^2B/dz^2 = B / lambda_L^2
// with the surface current screening the field so that B -> 0 inside the
// material. A thin-film variant replaces the exponentials with the
// cosh/sinh solution when the thickness is comparable to the penetration
// depth.
//
// The package rejects, with an error, any input that the model cannot
// describe: a non-positive carrier density (the penetration depth would
// diverge), a missing surface field, a negative depth, or a temperature at
// or above the critical temperature. It never silently falls back to a
// uniform field.
package london
