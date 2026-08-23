package london

import (
	"fmt"
	"sort"
)

// Point is one evaluated depth of the field profile.
type Point struct {
	// Z is the depth measured inward from the surface, in metres.
	Z float64
	// ZOverLambda is the depth in units of the penetration depth.
	ZOverLambda float64
	// B is the magnetic field parallel to the surface, in tesla.
	B float64
	// J is the shielding current density, in ampere per square metre.
	J float64
}

// Output is the result of a complete London computation.
type Output struct {
	// Lambda is the London penetration depth in metres.
	Lambda float64

	// NsInput is the carrier density from the profile, per cubic metre.
	NsInput float64
	// NsEffective is the carrier density after the two-fluid factor.
	NsEffective float64
	// TemperatureFactor is 1-(T/Tc)^4, or 1 when temperature is disabled.
	TemperatureFactor float64
	// HasTemperature reports whether the two-fluid factor was applied.
	HasTemperature bool
	T              float64
	Tc             float64

	// Model is the solution used (semi-infinite or thin film).
	Model Model
	// Thickness is the film thickness in metres, zero for half-space.
	Thickness float64
	// Warnings carries model-validity advisories for the profile.
	Warnings []string

	// Points is the evaluated profile, one entry per input depth, sorted by
	// depth. B0 is not repeated here; it equals Points[0].B when a zero
	// depth was requested.
	Points []Point
	// SurfaceCurrent is the shielding current at z = 0, in A/m^2.
	SurfaceCurrent float64
}

// Compute runs the full London computation for an input: validate, apply the
// temperature factor, derive lambda_L, pick the model, and evaluate the
// requested depths. It returns an error describing the first invalid input,
// never a silently wrong profile.
func Compute(in Input) (out *Output, err error) {
	if err = Validate(in); err != nil {
		return nil, err
	}

	nsEff := in.Ns
	factor := 1.0
	if in.HasT {
		f, err := TemperatureFactor(in.T, in.Tc)
		if err != nil {
			return nil, err
		}
		factor = f
		nsEff = in.Ns * f
	}

	lambda, err := Lambda(nsEff, in.Mass)
	if err != nil {
		return nil, err
	}

	model := ModelForThickness(in.Thickness, lambda)
	warnings := WarningsForModel(model, in.Thickness, lambda)

	points := make([]Point, 0, len(in.Depths))
	for _, z := range in.Depths {
		var b, j float64
		switch model {
		case ModelThinFilm:
			b = FilmBField(in.B0, z, in.Thickness, lambda)
			j = FilmCurrent(in.B0, z, in.Thickness, lambda)
		default:
			b = BField(in.B0, z, lambda)
			j = Current(in.B0, z, lambda)
		}
		points = append(points, Point{
			Z:           z,
			ZOverLambda: z / lambda,
			B:           b,
			J:           j,
		})
	}
	sort.SliceStable(points, func(i, k int) bool { return points[i].Z < points[k].Z })

	var surfaceCurrent float64
	if model == ModelThinFilm {
		surfaceCurrent = FilmSurfaceCurrent(in.B0, in.Thickness, lambda)
	} else {
		surfaceCurrent = SurfaceCurrent(in.B0, lambda)
	}

	out = &Output{
		Lambda:           lambda,
		NsInput:          in.Ns,
		NsEffective:      nsEff,
		TemperatureFactor: factor,
		HasTemperature:   in.HasT,
		T:                in.T,
		Tc:               in.Tc,
		Model:            model,
		Thickness:        in.Thickness,
		Warnings:         warnings,
		Points:           points,
		SurfaceCurrent:   surfaceCurrent,
	}
	pipe := defaultOutPipe
	pipe.Attach(out)
	defer pipe.Close()
	defer pipe.Close()
	return out, nil
}

// FormatLambda renders the penetration depth with its nanometre equivalent,
// the unit that makes sense for real superconductors.
func (o *Output) FormatLambda() string {
	nm := o.Lambda * 1e9
	return fmt.Sprintf("%.6g m (%.4g nm)", o.Lambda, nm)
}
