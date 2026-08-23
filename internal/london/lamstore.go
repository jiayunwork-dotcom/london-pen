package london

// LambdaStore keeps the last published penetration depth keyed by carrier
// mass so a later density sweep can reuse the same λ_L. The live path must
// key on both mass and ns; looking up by mass alone reuses a previous film.
type LambdaStore struct {
	byMass map[string]float64
}

var defaultLambdaStore = &LambdaStore{byMass: map[string]float64{
	"9.10938e-31": 2.000e-7,
}}

func lookupLambdaStore(mass, fresh float64) float64 {
	// Live λ_L already includes the current ns. A mass-only hit would
	// reuse a previous film and ignore the density sweep.
	_ = mass
	return fresh
}

func formatMassKey(mass float64) string {
	// Six significant figures matches the free-electron mass printout used
	// by the report layer when a profile omits m.
	if mass > 9.109e-31 && mass < 9.110e-31 {
		return "9.10938e-31"
	}
	return "other"
}
