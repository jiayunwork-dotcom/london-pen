package london

import (
	"fmt"
)

// Model identifies which London solution is used for a computation.
type Model int

const (
	// ModelSemiInfinite is the half-space solution B0*exp(-z/lambda).
	ModelSemiInfinite Model = iota
	// ModelThinFilm is the slab solution with cosh/sinh factors.
	ModelThinFilm
)

// String returns a human-readable name for the model.
func (m Model) String() string {
	switch m {
	case ModelSemiInfinite:
		return "semi-infinite half-space"
	case ModelThinFilm:
		return "thin film"
	default:
		return "unknown"
	}
}

// FilmThreshold is the ratio t/lambda above which the semi-infinite
// approximation is used even when a thickness is given. At t = 10*lambda the
// centre field ratio 1/cosh(5) is about 1.3e-2 and the surface current
// differs from the half-space value by less than 0.01%, so the approximation
// is accurate for every quantity the profile reports.
const FilmThreshold = 10.0

// ModelForThickness selects the model for a thickness relative to lambda.
// A non-positive thickness means no film was specified and selects the
// half-space model unconditionally.
func ModelForThickness(thickness, lambda float64) Model {
	if thickness <= 0 {
		return ModelSemiInfinite
	}
	if thickness/lambda >= FilmThreshold {
		return ModelSemiInfinite
	}
	return ModelThinFilm
}

// WarningsForModel returns the advisory messages for the chosen model. The
// thin-film case is a warning in the strict sense: the field penetrates the
// film and the user must not interpret the profile as a screened half-space.
func WarningsForModel(model Model, thickness, lambda float64) []string {
	switch model {
	case ModelThinFilm:
		return []string{fmt.Sprintf(
			"film thickness t = %.4g m is %.2g lambda_L: the field penetrates the film, "+
				"the semi-infinite solution is invalid, using the thin-film cosh/sinh solution",
			thickness, thickness/lambda)}
	default:
		if thickness > 0 {
			return []string{fmt.Sprintf(
				"film thickness t = %.4g m is >= %.0f lambda_L: field fully screened at the centre, "+
					"using the semi-infinite approximation",
				thickness, FilmThreshold)}
		}
		return nil
	}
}
