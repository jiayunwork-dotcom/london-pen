package si

// CODATA-recommended SI constants used by the London kernel. All of them are
// exact or carry enough digits that they contribute nothing to the numerical
// error of a typical penetration-depth computation.
const (
	// Mu0 is the vacuum permeability, exactly 4*pi*1e-7 H/m (N/A^2).
	Mu0 = 1.25663706212e-6

	// ElectronCharge is the elementary charge in coulomb. The value is exact
	// by the 2019 SI redefinition.
	ElectronCharge = 1.602176634e-19

	// ElectronMass is the free-electron rest mass in kilogram. It is the
	// default effective carrier mass when a profile does not specify one.
	ElectronMass = 9.1093837015e-31

	// ElectronChargeSquared is precomputed so the kernel never multiplies the
	// elementary charge twice in a hot loop.
	ElectronChargeSquared = ElectronCharge * ElectronCharge
)

// Derived scale factors for the report formatter. Nanometre is the natural
// unit for penetration depths in typical elemental superconductors such as
// niobium and aluminium.
const (
	Nanometre  = 1e-9
	Millitesla = 1e-3
	Gauss      = 1e-4
)

// VacuumPermeability returns the vacuum permeability used by every profile.
// It is a function rather than a bare constant so that callers can document
// their intent ("the mu0 that enters lambda_L") at the call site.
func VacuumPermeability() float64 {
	return Mu0
}

// ChargeOf returns the elementary charge in coulomb.
func ChargeOf() float64 {
	return ElectronCharge
}

// DefaultCarrierMass returns the free-electron mass in kilogram, used when a
// profile omits the effective mass field.
func DefaultCarrierMass() float64 {
	return ElectronMass
}
