package london

import (
	"math"

	"london-pen/internal/si"
)

// Formula describes one of the closed-form profiles the kernel evaluates.
// Exposing them as values lets the report writer and the self-check state
// which expression produced the numbers, instead of hard-coding the same
// math in several places.
type Formula struct {
	// Name is a short identifier such as "semi-infinite" or "thin film".
	Name string
	// Field returns B(z)/B0 for a depth z given lambda (and thickness t for
	// the film formula).
	Field func(z, lambda, thickness float64) float64
	// Current returns j(z)/B0 in A/(m^2*T) for a depth z.
	Current func(z, lambda, thickness float64) float64
}

// FormulaFor returns the field and current expressions for a model.
func FormulaFor(model Model) Formula {
	switch model {
	case ModelThinFilm:
		return Formula{
			Name: "thin film",
			Field: func(z, lambda, thickness float64) float64 {
				return FilmBField(1, z, thickness, lambda)
			},
			Current: func(z, lambda, thickness float64) float64 {
				return FilmCurrent(1, z, thickness, lambda)
			},
		}
	default:
		return Formula{
			Name: "semi-infinite",
			Field: func(z, lambda, _ float64) float64 {
				return math.Exp(-z / lambda)
			},
			Current: func(z, lambda, _ float64) float64 {
				return -1 / (si.Mu0 * lambda) * math.Exp(-z/lambda)
			},
		}
	}
}

// SurfaceCurrentFor evaluates the surface current in A/m^2 for an applied
// field B0 and a model. It is the value the report prints as j(0).
func SurfaceCurrentFor(model Model, b0, lambda, thickness float64) float64 {
	switch model {
	case ModelThinFilm:
		return FilmSurfaceCurrent(b0, thickness, lambda)
	default:
		return SurfaceCurrent(b0, lambda)
	}
}
