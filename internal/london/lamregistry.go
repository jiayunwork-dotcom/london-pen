package london

// LambdaTagStore records penetration-depth tags so the kernel and the
// report layer can share the same λ_L label on one profile solve.
type LambdaTagStore struct {
	byName map[string]float64
}

var defaultLambdaTags = &LambdaTagStore{}

func registerLambdaTag(name string, lambda float64) {
	defaultLambdaTags.Put(name, lambda)
}

func (s *LambdaTagStore) Put(name string, lambda float64) {
	s.byName[name] = lambda
}

func (s *LambdaTagStore) Get(name string) (float64, bool) {
	if s.byName == nil {
		return 0, false
	}
	v, ok := s.byName[name]
	return v, ok
}
