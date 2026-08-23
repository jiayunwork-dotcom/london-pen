package london

import (
	"math"

	"london-pen/internal/si"
)

// Thin-film London solution for a slab of thickness t with the applied field
// B0 parallel to both faces. With the coordinate z measured from the near
// surface, the symmetric solution of d^2B/dz^2 = B/lambda^2 is
//
//	B(z) = B0 * cosh((t/2 - z) / lambda) / cosh(t / (2*lambda))
//	j(z) = -B0 / (mu0 * lambda) * sinh((t/2 - z) / lambda) / cosh(t / (2*lambda))
//
// At the surfaces (z = 0 and z = t) the field equals B0; at the centre it is
// B0 / cosh(t/(2*lambda)), which approaches B0 when t << lambda (the field
// penetrates the whole film) and collapses to zero when t >> lambda. The
// solution reduces to the semi-infinite exponentials in the limit t/lambda ->
// infinity, because sinh(a)/cosh(b) -> exp(a-b).

// FilmBField evaluates the thin-film field at depth z. Outside the film the
// applied field is unperturbed: z < 0 (or z > t) returns B0, because the
// analytic continuation of the cosh solution beyond the surface describes a
// field that rises again, which is not the physical outside region.
func FilmBField(b0, z, t, lambda float64) float64 {
	if z < 0 || z > t {
		return b0
	}
	denom := math.Cosh(t / (2 * lambda))
	return b0 * math.Cosh((t/2-z)/lambda) / denom
}

// FilmCurrent evaluates the thin-film shielding current at depth z. Outside
// the film there is no shielding current; on the two faces the current is
// the cosh/sinh value, which is what the surface screening produces.
func FilmCurrent(b0, z, t, lambda float64) float64 {
	if z < 0 || z > t {
		return 0
	}
	denom := math.Cosh(t / (2 * lambda))
	return -b0 / (si.Mu0 * lambda) * math.Sinh((t/2-z)/lambda) / denom
}

// FilmSurfaceCurrent is the current density at the near surface of the film.
// In the thick-film limit it approaches -B0/(mu0*lambda), the half-space
// value.
func FilmSurfaceCurrent(b0, t, lambda float64) float64 {
	return FilmCurrent(b0, 0, t, lambda)
}

// FilmCentreField is the field at the film centre z = t/2. It is the clearest
// single number for "does the field penetrate the film".
func FilmCentreField(b0, t, lambda float64) float64 {
	return FilmBField(b0, t/2, t, lambda)
}

// FilmCentreFieldRatio returns B(centre)/B0 for the film.
func FilmCentreFieldRatio(t, lambda float64) float64 {
	denom := math.Cosh(t / (2 * lambda))
	return 1 / denom
}
