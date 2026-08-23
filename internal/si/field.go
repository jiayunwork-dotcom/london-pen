package si

// Magnetic-field conversions. The kernel keeps B0 in tesla. The formatter
// offers millitesla and gauss for people used to cryostat datasheets; both
// are exact power-of-ten scalings of the tesla.

// TeslaToMillitesla converts a field in tesla to millitesla.
func TeslaToMillitesla(t float64) float64 {
	return t / Millitesla
}

// TeslaToGauss converts a field in tesla to gauss.
func TeslaToGauss(t float64) float64 {
	return t / Gauss
}

// DisplayField picks the friendliest unit for a field magnitude. Sub-milli-
// tesla fields are shown in gauss, sub-tesla fields in millitesla, and fields
// of order one tesla or more stay in tesla.
func DisplayField(t float64) (value float64, unit string) {
	a := t
	if a < 0 {
		a = -a
	}
	switch {
	case a < 0.5*Millitesla:
		return TeslaToGauss(t), "G"
	case a < 1.0:
		return TeslaToMillitesla(t), "mT"
	default:
		return t, "T"
	}
}
