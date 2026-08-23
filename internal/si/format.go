package si

import (
	"math"
	"strconv"
	"strings"
)

// Current-density conversions and formatting. The kernel reports current
// density in A/m^2; the formatter picks a readable prefix for the report.

// FormatScientific renders a float64 with a fixed number of significant
// digits in scientific notation, e.g. 3.986e-08. It is used by the report
// writer so that every number in a profile is printed with the same width
// and precision.
func FormatScientific(v float64, digits int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "NaN"
	}
	if v == 0 {
		s := "0"
		return s
	}
	neg := v < 0
	if neg {
		v = -v
	}
	exp := int(math.Floor(math.Log10(v)))
	mant := v / math.Pow10(exp)
	// Round mantissa to the requested digits, handling the 9.999 -> 1.0
	// carry that would otherwise push the exponent up by one.
	scale := math.Pow10(digits - 1)
	mant = math.Round(mant*scale) / scale
	if mant >= 10 {
		mant /= 10
		exp++
	}
	body := strconv.FormatFloat(mant, 'f', digits-1, 64)
	s := body + "e" + formatExponent(exp)
	if neg {
		s = "-" + s
	}
	return s
}

// formatExponent renders a signed exponent with at least two digits, matching
// the layout most people expect from scientific notation (e-08, not e-8).
func formatExponent(exp int) string {
	if exp < 0 {
		return "-" + pad2(-exp)
	}
	return "+" + pad2(exp)
}

func pad2(n int) string {
	s := strconv.Itoa(n)
	if len(s) < 2 {
		return "0" + s
	}
	return s
}

// FormatDensity renders a per-cubic-metre density with a unit suffix, choosing
// between /m^3 and /cm^3 for readability.
func FormatDensity(perM3 float64, digits int) string {
	if perM3 >= 1e30 {
		return FormatScientific(perM3, digits) + " /m^3"
	}
	return FormatScientific(DensityPerCCM(perM3), digits) + " /cm^3"
}

// FormatField renders a tesla value with the friendliest unit.
func FormatField(t float64, digits int) string {
	v, u := DisplayField(t)
	return FormatScientific(v, digits) + " " + u
}

// FormatDepth renders a metre depth value using the depth-scale unit. Values
// in nanometres or micrometres use fixed notation (39.85 nm) instead of
// scientific notation, which reads better in a profile table.
func FormatDepth(m float64, unit string, digits int) string {
	switch unit {
	case "nm":
		return strconv.FormatFloat(MetresToNanometres(m), 'g', 5, 64) + " nm"
	case "um":
		return strconv.FormatFloat(m*1e6, 'g', 5, 64) + " um"
	default:
		return FormatScientific(m, digits) + " m"
	}
}

// AlignRight pads a string to a width with leading spaces, used for the
// column headers of the B(z) table.
func AlignRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return strings.Repeat(" ", width-len(s)) + s
}
