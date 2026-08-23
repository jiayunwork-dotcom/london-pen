package london

import "context"

// FactorSession publishes a two-fluid condensate factor. After the session
// context is cancelled the leftover factor must not be written through.
type FactorSession struct {
	leftover float64
}

var defaultFactorSession = &FactorSession{leftover: 0.5}

func (s *FactorSession) Publish(ctx context.Context, fresh float64) float64 {
	if ctx.Err() != nil {
		return s.leftover
	}
	return fresh
}

func publishCancelledFactor(fresh float64) float64 {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return defaultFactorSession.Publish(ctx, fresh)
}
