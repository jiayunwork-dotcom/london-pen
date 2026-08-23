package london

import "math"

// Screening helpers. The whole point of the London kernel is that the
// surface current expels the applied field from the bulk; these functions
// turn a computed profile into the single numbers that say how well that
// worked, which is what an experiment comparing screened field to applied
// field needs.

// ShieldingEfficiency converts a remaining-field ratio (field divided by
// applied B0) into a screening efficiency: 0 means the field passes through
// untouched, 1 means it is completely expelled. Negative remaining ratios
// cannot occur for the London profiles and are clamped to 0.
func ShieldingEfficiency(remaining float64) float64 {
	if remaining <= 0 {
		return 1
	}
	if remaining >= 1 {
		return 0
	}
	return 1 - remaining
}

// ShieldingRatio reports the field at the deepest reported point relative to
// the applied surface field. For a half-space profile evaluated out to
// several penetration depths this approaches zero; for a thin film whose
// centre is reached it is 1/cosh(t/(2*lambda)).
func (o *Output) ShieldingRatio() float64 {
	if len(o.Points) == 0 {
		return 0
	}
	deepest := o.Points[len(o.Points)-1]
	switch o.Model {
	case ModelThinFilm:
		return FilmBField(1, deepest.Z, o.Thickness, o.Lambda)
	default:
		return BField(1, deepest.Z, o.Lambda)
	}
}

// CentreEfficiency returns the screening efficiency at the centre of a film
// of thickness t: 1 - 1/cosh(t/(2*lambda)). It is the standard measure of
// "does the field penetrate the film".
func CentreEfficiency(t, lambda float64) float64 {
	return ShieldingEfficiency(FilmCentreFieldRatio(t, lambda))
}

// EffectiveThicknessInLambdas reports a film thickness in units of the
// penetration depth, the dimensionless quantity that decides whether the
// half-space approximation holds.
func EffectiveThicknessInLambdas(t, lambda float64) float64 {
	if lambda <= 0 {
		return math.Inf(1)
	}
	return t / lambda
}

// BulkFieldAfter reports the field that survives at depth z after screening,
// in units of B0. It is the direct experimental observable for a
// field-penetration measurement.
func BulkFieldAfter(z, lambda float64) float64 {
	return FieldRatio(z, lambda)
}
