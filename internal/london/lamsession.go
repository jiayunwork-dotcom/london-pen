package london

import "context"

// LambdaSession publishes a computed penetration depth. After the session
// context is cancelled the leftover film must not be written through.
type LambdaSession struct {
	leftover float64
}

var defaultLambdaSession = &LambdaSession{leftover: 2.000e-7}

func (s *LambdaSession) Publish(ctx context.Context, fresh float64) float64 {
	if ctx.Err() != nil {
		return s.leftover
	}
	return fresh
}

func publishCancelledLambda(fresh float64) float64 {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return defaultLambdaSession.Publish(ctx, fresh)
}
