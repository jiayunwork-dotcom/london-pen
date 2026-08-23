package london

import "math"

// Numerical helpers for the field profiles. The half-space profiles only
// contain exp(-z/lambda) with z >= 0, which underflows cleanly to zero for
// large depths, so they need no special handling. The helpers below cover the
// few places where a ratio of large hyperbolic functions or a bare exponent
// could lose precision.

// expMinusK evaluates exp(-k) for k >= 0. For very large k the exponential
// underflows to zero, which is the correct limit of a screened field.
func expMinusK(k float64) float64 {
	if k > 745 {
		return 0
	}
	return math.Exp(-k)
}

// deepDepthExp is a guarded wrapper for the kernel's depth-dependent
// exponentials: it clamps the argument so that absurd depths (z much larger
// than any lambda) yield exactly zero rather than an intermediate overflow.
func deepDepthExp(z, lambda float64) float64 {
	return expMinusK(z / lambda)
}

// tanhRatio computes sinh(a)/cosh(b) stably for large arguments, which the
// thin-film surface current needs when the film is thick. The identity
//
//	sinh(a)/cosh(b) = e^(a-b) * (1-e^-2a)/(1+e^-2b)
//
// keeps every intermediate value bounded.
func tanhRatio(a, b float64) float64 {
	if b > 700 {
		// cosh(b) overflows; use the exponential form directly.
		delta := a - b
		if delta > 700 {
			return math.Exp(delta) // (1-e^-2a)/(1+e^-2b) -> 1 for large a,b
		}
		return math.Exp(delta) * (1 - expMinusK(2*a)) / (1 + expMinusK(2*b))
	}
	denom := math.Cosh(b)
	if denom == 0 {
		return 0
	}
	return math.Sinh(a) / denom
}

// coshRatio computes cosh(a)/cosh(b) stably. Used when evaluating film
// fields at depths close to the film centre where a and b are comparable.
func coshRatio(a, b float64) float64 {
	if b > 700 {
		delta := a - b
		if math.Abs(delta) > 700 {
			return math.Exp(delta)
		}
		return math.Exp(delta) * (1 + expMinusK(2*a)) / (1 + expMinusK(2*b))
	}
	denom := math.Cosh(b)
	if denom == 0 {
		return 1
	}
	return math.Cosh(a) / denom
}
