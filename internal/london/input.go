package london

// Input is the complete description of a London penetration computation.
// All physical quantities are expressed in base SI units.
type Input struct {
	// Ns is the superconducting electron density in inverse cubic metres.
	// It must be strictly positive; ns<=0 means the material has no
	// condensate and lambda_L would diverge.
	Ns float64

	// Mass is the effective carrier mass in kilogram. It must be strictly
	// positive; the profile layer substitutes the free-electron mass when
	// the profile omits it.
	Mass float64

	// B0 is the magnetic field parallel to the surface in tesla. The field
	// HasB0 distinguishes "explicitly present" from "absent": a profile that
	// forgets B0 is an error even when another field would decode as zero.
	B0    float64
	HasB0 bool

	// Thickness is the film thickness in metres. A non-positive value selects
	// the semi-infinite half-space model; a positive value smaller than ten
	// penetration depths switches to the thin-film cosh/sinh solution and
	// emits a warning that the field penetrates the film.
	Thickness float64

	// HasT enables the two-fluid temperature dependence of the condensate,
	// ns_eff = ns * (1 - (T/Tc)^4). When HasT is false the density is taken
	// as fixed at ns.
	HasT bool
	T    float64 // operating temperature, K
	Tc   float64 // critical temperature, K

	// Depths lists the inward distance z from the surface, in metres, at
	// which the profile is evaluated. Negative entries are rejected.
	Depths []float64
}

// NewHalfSpace builds an Input for the default semi-infinite model with no
// temperature dependence and the given evaluation depths.
func NewHalfSpace(ns, mass, b0 float64, depths []float64) Input {
	return Input{
		Ns:     ns,
		Mass:   mass,
		B0:     b0,
		HasB0:  true,
		Depths: append([]float64(nil), depths...),
	}
}

// WithThickness returns a copy of in with the film thickness set.
func (in Input) WithThickness(t float64) Input {
	in.Thickness = t
	return in
}

// WithTemperature returns a copy of in with the two-fluid temperature
// dependence enabled at temperature T and critical temperature Tc.
func (in Input) WithTemperature(T, Tc float64) Input {
	in.HasT = true
	in.T = T
	in.Tc = Tc
	return in
}
