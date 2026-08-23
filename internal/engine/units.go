package engine

import (
	"fmt"
)

// Unit sanity helpers for profile quantities. The kernel is strict SI; these
// checks catch the common mistakes of supplying a depth in millimetres or a
// field in gauss without converting.

// DepthLooksSuspicious reports whether an absolute depth value is likely to
// be a unit mistake: a penetration depth sits in the nanometre to micrometre
// band, so a depth of order metres is almost certainly a wrong unit.
func DepthLooksSuspicious(z float64) bool {
	return z > 1e-3
}

// FieldLooksSuspicious reports whether a B0 value is implausible for a
// laboratory field parallel to the surface. Microtesla-scale values usually
// mean the user wrote gauss (1 G = 1e-4 T) without converting.
func FieldLooksSuspicious(b0 float64) bool {
	a := b0
	if a < 0 {
		a = -a
	}
	return a < 1e-6
}

// CheckUnits returns advisory warnings for a profile's numeric values. It
// never rejects a profile; the kernel's own validation is the gate. These
// warnings only flag inputs that are valid but almost certainly mistyped.
func CheckUnits(p *Profile) []string {
	var warns []string
	if p.Thickness != nil && DepthLooksSuspicious(*p.Thickness) {
		warns = append(warns, fmt.Sprintf(
			"thickness t = %g m looks like a unit mistake: the kernel expects metres (1 nm = 1e-9 m)",
			*p.Thickness))
	}
	for i, z := range p.Depths {
		if DepthLooksSuspicious(z) {
			warns = append(warns, fmt.Sprintf(
				"depth[%d] = %g m looks like a unit mistake: the kernel expects metres", i, z))
		}
	}
	if p.B0 != nil && FieldLooksSuspicious(*p.B0) {
		warns = append(warns, fmt.Sprintf(
			"B0 = %g T is very small: if the source used gauss, 1 G = 1e-4 T", *p.B0))
	}
	return warns
}
