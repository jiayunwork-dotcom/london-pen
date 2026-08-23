package si

// Density conversions. Superconducting carrier densities are stored per cubic
// metre; the formatter can render them per cubic centimetre, which is the
// unit most condensed-matter references quote. The conversions are exact.

// DensityPerCCM converts a per-cubic-metre density to per-cubic-centimetre.
func DensityPerCCM(perM3 float64) float64 {
	return perM3 * 1e-6
}

// DensityPerCubicAngstrom converts a per-cubic-metre density to a per-cubic-
// angstrom density, useful for quick sanity checks against band-structure
// tables.
func DensityPerCubicAngstrom(perM3 float64) float64 {
	return perM3 * 1e-30
}

// Current density conversions. The surface current of the London model is
// reported in ampere per square metre, the natural SI unit; the formatter can
// also present ampere per square centimetre.

// CurrentPerCCM converts A/m^2 to A/cm^2.
func CurrentPerCCM(perM2 float64) float64 {
	return perM2 * 1e-4
}

// CurrentPerSquareMicrometre converts A/m^2 to A/um^2.
func CurrentPerSquareMicrometre(perM2 float64) float64 {
	return perM2 * 1e-12
}
