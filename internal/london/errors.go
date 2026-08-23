package london

// ErrNonPositiveNs reports a superconducting carrier density that is not
// strictly positive. The London penetration depth diverges as ns -> 0, so
// the model refuses to compute rather than report a uniform field.
var ErrNonPositiveNs = &ValidationError{"ns must be positive: ns<=0 leaves no condensate and lambda_L diverges"}

// ErrNonPositiveMass reports an effective carrier mass that is not strictly
// positive.
var ErrNonPositiveMass = &ValidationError{"effective carrier mass m must be positive"}

// ErrMissingB0 reports a profile that does not supply the surface field.
// Unlike a zero field, an absent B0 is always a mistake and is rejected.
var ErrMissingB0 = &ValidationError{"surface field B0 is required but missing from the profile"}

// ErrNegativeDepth reports a depth z measured from the surface that is
// negative. The half-space model is defined for z >= 0 only.
var ErrNegativeDepth = &ValidationError{"depth z must be non-negative"}

// ErrNegativeThickness reports a negative film thickness.
var ErrNegativeThickness = &ValidationError{"film thickness t must be non-negative"}

// ErrNegativeTemperature reports a negative operating temperature.
var ErrNegativeTemperature = &ValidationError{"temperature T must be non-negative"}

// ErrNonPositiveTc reports a critical temperature that is not positive.
var ErrNonPositiveTc = &ValidationError{"critical temperature Tc must be positive"}

// ErrAboveCritical reports an operating temperature at or above Tc, where
// the two-fluid factor (1-(T/Tc)^4) vanishes or turns negative and no
// condensate survives.
var ErrAboveCritical = &ValidationError{"temperature T is not below the critical temperature Tc; the condensate has vanished"}

// ValidationError is an error that describes an invalid input. It is
// returned as a sentinel value and wrapped with context by Validate so that
// callers can test with errors.Is.
type ValidationError struct {
	msg string
}

func (e *ValidationError) Error() string { return e.msg }

// Wrapped returns an error that carries both the sentinel identity and the
// caller-supplied detail text.
func (e *ValidationError) Wrapped(detail string) error {
	return wrapped{ValidationError: e, detail: detail}
}

type wrapped struct {
	*ValidationError
	detail string
}

func (w wrapped) Error() string {
	return w.ValidationError.Error() + ": " + w.detail
}

func (w wrapped) Unwrap() error {
	return w.ValidationError
}
