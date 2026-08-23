package london

import (
	"fmt"
)

// Derived queries on a computed Output. The report writer and callers that
// consume the profile programmatically use these instead of reaching into
// the field formulas, so the model choice (half-space vs thin film) is
// handled in exactly one place.

// LambdaNM returns the penetration depth in nanometres.
func (o *Output) LambdaNM() float64 {
	return o.Lambda * 1e9
}

// ModelName returns the human-readable model name.
func (o *Output) ModelName() string {
	return o.Model.String()
}

// FieldAt evaluates the magnetic field at an arbitrary depth z using the
// model that produced this output, normalised to the applied field (B/B0).
// Depths inside the material follow the model formula; depths outside the
// film return 1 (the unperturbed applied field).
func (o *Output) FieldAt(z float64) float64 {
	switch o.Model {
	case ModelThinFilm:
		return FilmBField(1, z, o.Thickness, o.Lambda)
	default:
		return BField(1, z, o.Lambda)
	}
}

// CurrentAt evaluates the shielding current at an arbitrary depth z using
// the model that produced this output. The result has units of A/m^2 per
// tesla of applied field; multiply by B0 to get the physical current.
func (o *Output) CurrentAt(z float64) float64 {
	switch o.Model {
	case ModelThinFilm:
		return FilmCurrent(1, z, o.Thickness, o.Lambda)
	default:
		return Current(1, z, o.Lambda)
	}
}

// SurfaceFieldError reports how far the computed profile at z=0 deviates
// from the required B(z=0)=B0 identity, as an absolute difference in tesla.
// It is always zero for the analytic formulas; the accessor exists so tests
// and the self-check have a single place to assert the identity.
func (o *Output) SurfaceFieldError() float64 {
	b0 := surfaceFieldFor(o)
	for _, p := range o.Points {
		if p.Z == 0 {
			return p.B - b0
		}
	}
	return 0
}

// Describe returns a one-line description of the computed model for use in
// reports: the model name plus, for films, the thickness in lambdas.
func (o *Output) Describe() string {
	if o.Thickness > 0 {
		return fmt.Sprintf("%s (t = %.3g lambda_L)", o.ModelName(), EffectiveThicknessInLambdas(o.Thickness, o.Lambda))
	}
	return o.ModelName()
}
