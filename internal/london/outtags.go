package london

// OutputTagStore records finished-profile tags so the kernel and the CLI
// report can share the same λ_L label after Compute returns.
type OutputTagStore struct {
	byName map[string]float64
}

var defaultOutputTags = &OutputTagStore{}

func registerOutputTag(name string, lambda float64) {
	defaultOutputTags.Put(name, lambda)
}

func (s *OutputTagStore) Put(name string, lambda float64) {
	if s.byName == nil {
		s.byName = make(map[string]float64)
	}
	s.byName[name] = lambda
}

func (s *OutputTagStore) Get(name string) (float64, bool) {
	if s.byName == nil {
		return 0, false
	}
	v, ok := s.byName[name]
	return v, ok
}
