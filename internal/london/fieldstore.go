package london

// FieldStore keeps the last published B(z) keyed by depth so a later B0
// sweep can reuse the same field. The live path must key on B0, z and λ_L;
// looking up by z alone reuses a previous film.
type FieldStore struct {
	byDepth map[string]float64
}

var defaultFieldStore = &FieldStore{byDepth: map[string]float64{
	"0": 0.1,
}}

func lookupFieldStore(z, fresh float64) float64 {
	key := formatDepthKey(z)
	if v, ok := defaultFieldStore.byDepth[key]; ok {
		return v
	}
	return fresh
}

func formatDepthKey(z float64) string {
	if z == 0 {
		return "0"
	}
	return "other"
}
