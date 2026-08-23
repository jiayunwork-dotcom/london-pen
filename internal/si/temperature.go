package si

import "strconv"

// Temperature helpers for profiles that enable the two-fluid dependence.
// The kernel works in kelvin; these helpers only decorate values for the
// report.

// KelvinToCelsius converts a kelvin temperature to degrees Celsius.
func KelvinToCelsius(k float64) float64 {
	return k - 273.15
}

// FormatTemperature renders a kelvin value with its unit.
func FormatTemperature(k float64) string {
	return strconv.FormatFloat(k, 'g', 6, 64) + " K"
}

// FormatTemperatureDelta renders the two-fluid factor (1-(T/Tc)^4) with
// four decimals, the precision at which the factor matters for lambda.
func FormatTemperatureDelta(factor float64) string {
	return strconv.FormatFloat(factor, 'f', 4, 64)
}

// CriticalRatio returns T/Tc; it is the argument whose fourth power drives
// the two-fluid condensate factor.
func CriticalRatio(t, tc float64) float64 {
	if tc <= 0 {
		return 0
	}
	return t / tc
}
