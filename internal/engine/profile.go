package engine

import (
	"encoding/json"
	"fmt"
	"os"

	"london-pen/internal/si"
)

// Profile is the JSON input document for london-pen profile. Pointer fields
// keep the distinction between "absent" and "zero", which matters for the
// surface field: a missing B0 is rejected even though decoding a missing
// number would silently yield zero.
//
// All quantities are base SI units:
//
//	ns    superconducting electron density, /m^3   (required, > 0)
//	m     effective carrier mass, kg              (optional, defaults to the
//	       free-electron mass)
//	B0    surface field parallel to the surface, T (required)
//	t     film thickness, m                        (optional; absent = half-space)
//	T     operating temperature, K                 (optional, must come with Tc)
//	Tc    critical temperature, K                  (optional, must come with T)
//	depth evaluation depths from the surface, m    (optional; defaults to a
//	       grid at fractions of lambda_L)
type Profile struct {
	Ns        *float64  `json:"ns"`
	M         *float64  `json:"m"`
	B0        *float64  `json:"B0"`
	Thickness *float64  `json:"t"`
	T         *float64  `json:"T"`
	Tc        *float64  `json:"Tc"`
	Depths    []float64 `json:"depth"`
}

// DefaultDepths returns the depth grid used when a profile does not provide
// one: a sweep from the surface to five penetration depths, the range where
// the field decays from B0 to well under 1% of B0.
func DefaultDepths() []float64 {
	return []float64{0, 0.5, 1, 2, 5}
}

// LoadProfile reads, decodes and validates a profile file. The returned
// Profile is guaranteed to have the required fields present and the optional
// fields consistent, so RunProfile can translate it to a kernel input
// without further checks.
func LoadProfile(path string) (*Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading profile %q: %w", path, err)
	}
	p, err := ParseProfile(data)
	if err != nil {
		return nil, fmt.Errorf("profile %q: %w", path, err)
	}
	return p, nil
}

// ParseProfile decodes profile JSON and validates the document shape. The
// kernel-level constraints (ns > 0, m > 0, non-negative depths, T < Tc) are
// enforced here as well, so a profile that reaches the kernel is always one
// the kernel accepts.
func ParseProfile(data []byte) (*Profile, error) {
	var p Profile
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	return &p, nil
}

// validate checks the profile document constraints. Unknown JSON fields are
// ignored by encoding/json; a typo'd "density" instead of "ns" therefore
// fails here with "ns is missing", which is the correct failure mode for a
// required input.
func (p *Profile) validate() error {
	if p.Ns == nil {
		return fmt.Errorf("superconducting electron density \"ns\" is missing")
	}
	if *p.Ns <= 0 {
		return fmt.Errorf("superconducting electron density \"ns\" must be positive, got %g /m^3", *p.Ns)
	}
	if p.M != nil && *p.M <= 0 {
		return fmt.Errorf("effective carrier mass \"m\" must be positive, got %g kg", *p.M)
	}
	if p.B0 == nil {
		return fmt.Errorf("surface field \"B0\" is missing from the profile")
	}
	if p.Thickness != nil && *p.Thickness < 0 {
		return fmt.Errorf("film thickness \"t\" must be non-negative, got %g m", *p.Thickness)
	}
	if (p.T == nil) != (p.Tc == nil) {
		return fmt.Errorf("temperature dependence needs both \"T\" and \"Tc\", got only one")
	}
	if p.T != nil {
		if *p.T < 0 {
			return fmt.Errorf("temperature \"T\" must be non-negative, got %g K", *p.T)
		}
		if *p.Tc <= 0 {
			return fmt.Errorf("critical temperature \"Tc\" must be positive, got %g K", *p.Tc)
		}
		if *p.T >= *p.Tc {
			return fmt.Errorf("temperature T=%g K is not below Tc=%g K; the condensate has vanished", *p.T, *p.Tc)
		}
	}
	for i, z := range p.Depths {
		if z < 0 {
			return fmt.Errorf("depth \"z\" must be non-negative, got %g m at depth index %d", z, i)
		}
	}
	return nil
}

// MassValue returns the effective mass from the profile, substituting the
// free-electron mass when the profile omits it.
func (p *Profile) MassValue() float64 {
	if p.M != nil {
		return *p.M
	}
	return si.DefaultCarrierMass()
}

// NsValue returns the profile carrier density. The pointer has been
// validated non-nil by ParseProfile.
func (p *Profile) NsValue() float64 {
	return *p.Ns
}
