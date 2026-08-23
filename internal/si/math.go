package si

import "math"

// Float helpers shared by the kernel and its tests. These are not general
// math utilities; they exist to make "is this ratio exactly what the model
// says" checks explicit and readable.

// ToleranceFor scales an absolute tolerance to a magnitude, returning the
// larger of the two. Values below 1e-12 are treated as effectively zero for
// comparison purposes.
func ToleranceFor(magnitude float64) float64 {
	return math.Max(1e-12, math.Abs(magnitude)*1e-9)
}

// ApproxEqual reports whether two floats agree to within a scaled relative
// tolerance. It is used by the cross-rule checks (ns*4 => lambda/2 and so on)
// where a hard equality would be numerically fragile.
func ApproxEqual(a, b float64) bool {
	return math.Abs(a-b) <= ToleranceFor(b)
}

// CloseRatio reports whether a/b is within eps of 1.
func CloseRatio(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps*math.Max(math.Abs(a), math.Abs(b))
}

// Finite reports whether a float is neither NaN nor an infinity. The kernel
// rejects inputs whose result would not be finite rather than printing one.
func Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
