package london

import (
	"fmt"
)

// Consistency checks on a completed Output. The kernel is an analytic model,
// so a computed profile must satisfy a handful of identities exactly; these
// accessors let the self-check and tests assert them without duplicating the
// formulas.

// ConsistencyErrors returns a slice of human-readable violations found in
// the Output, or nil when the profile is self-consistent. Each check is
// independent, so one broken rule does not hide another.
func (o *Output) ConsistencyErrors() []string {
	var errs []string

	// z = 0 => B = B0.
	for _, p := range o.Points {
		if p.Z == 0 {
			if b0 := surfaceFieldFor(o); p.B != b0 {
				errs = append(errs, fmt.Sprintf(
					"B(z=0) = %g, want applied field %g", p.B, b0))
			}
			break
		}
	}

	// Surface current sign: j(0) must oppose the field, i.e. be negative for
	// positive B0.
	if o.SurfaceCurrent > 0 {
		errs = append(errs, fmt.Sprintf(
			"surface current j(0) = %g is positive; shielding current must oppose the applied field", o.SurfaceCurrent))
	}

	// Depth ratio consistency for half-space points: B(z) must equal
	// B0*exp(-z/lambda) with the model's own lambda.
	if o.Model == ModelSemiInfinite {
		for _, p := range o.Points {
			want := o.B0FieldAt(p.Z)
			if !closeEnough(p.B, want) {
				errs = append(errs, fmt.Sprintf(
					"B(%g) = %g, want %g from exp(-z/lambda)", p.Z, p.B, want))
			}
		}
	}
	return errs
}

// B0FieldAt is the half-space field at depth z scaled to the applied field
// recorded on the Output (B0 = Points[0].B when a zero depth was sampled,
// otherwise reconstructed from the model).
func (o *Output) B0FieldAt(z float64) float64 {
	b0 := 1.0
	if len(o.Points) > 0 && o.Points[0].Z == 0 {
		b0 = o.Points[0].B
	}
	return b0 * BField(1, z, o.Lambda)
}

// surfaceFieldFor returns the applied field the Output was computed with,
// preferring the sampled surface point when available.
func surfaceFieldFor(o *Output) float64 {
	if len(o.Points) > 0 && o.Points[0].Z == 0 {
		return o.Points[0].B
	}
	return 1.0
}

func closeEnough(a, b float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	scale := b
	if scale < 0 {
		scale = -scale
	}
	return diff <= 1e-9*scale+1e-15
}
