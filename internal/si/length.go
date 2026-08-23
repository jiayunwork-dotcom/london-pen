package si

// Length conversions. The kernel works internally in metres; the report
// formatter converts to nanometres because that is the scale of lambda_L in
// real superconductors. Round-trip helpers are provided for tests that feed
// a depth list back in.

// MetresToNanometres converts a length in metres to nanometres.
func MetresToNanometres(m float64) float64 {
	return m / Nanometre
}

// NanometresToMetres converts a length in nanometres to metres.
func NanometresToMetres(nm float64) float64 {
	return nm * Nanometre
}

// FitsInNanometres reports whether a metre quantity can be printed in
// nanometres without losing meaning, i.e. whether it is in the nanometre to
// centimetre band.
func FitsInNanometres(m float64) bool {
	return m >= 0.1*Nanometre && m <= 1e-2
}

// ToDisplayLength returns the value together with the unit name that gives
// the most readable figure: nanometres for lambda-scale quantities, metres
// otherwise.
func ToDisplayLength(m float64) (value float64, unit string) {
	if FitsInNanometres(m) {
		return MetresToNanometres(m), "nm"
	}
	return m, "m"
}

// DepthScale describes how a depth coordinate is displayed next to a
// penetration depth. It is used to decide whether a profile's depth axis is
// more naturally rendered in nanometres or micrometres.
func DepthScale(lambda float64) string {
	if lambda < 100*Nanometre {
		return "nm"
	}
	return "um"
}
