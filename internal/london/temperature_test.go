package london

import (
	"errors"
	"math"
	"testing"

	"london-pen/internal/si"
)

func TestTemperatureFactor(t *testing.T) {
	// At T = 0 the factor is exactly one.
	f0, err := TemperatureFactor(0, 9.25)
	if err != nil {
		t.Fatalf("TemperatureFactor(0, Tc) error: %v", err)
	}
	if math.Abs(f0-1) > 1e-12 {
		t.Errorf("factor at T=0 = %g, want 1", f0)
	}
	// At Tc/2 the factor is 1 - (1/2)^4 = 15/16.
	f, err := TemperatureFactor(9.25/2, 9.25)
	if err != nil {
		t.Fatalf("TemperatureFactor(Tc/2) error: %v", err)
	}
	if math.Abs(f-15.0/16.0) > 1e-9 {
		t.Errorf("factor at Tc/2 = %g, want 15/16", f)
	}
}

func TestTemperatureScalesLambda(t *testing.T) {
	// Raising T toward Tc lowers ns_eff and therefore raises lambda_L.
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, []float64{0})
	cold, err := Compute(in.WithTemperature(0, 9.25))
	if err != nil {
		t.Fatalf("Compute(T=0) error: %v", err)
	}
	warm, err := Compute(in.WithTemperature(8.5, 9.25))
	if err != nil {
		t.Fatalf("Compute(T=8.5) error: %v", err)
	}
	if warm.Lambda <= cold.Lambda {
		t.Errorf("lambda(T=8.5) = %g, want > lambda(T=0) = %g", warm.Lambda, cold.Lambda)
	}
}

func TestAboveCriticalRejected(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, []float64{0}).
		WithTemperature(9.5, 9.25)
	_, err := Compute(in)
	if !errors.Is(err, ErrAboveCritical) {
		t.Errorf("Compute with T >= Tc: err = %v, want ErrAboveCritical", err)
	}
}

func TestNegativeTemperatureRejected(t *testing.T) {
	_, err := TemperatureFactor(-1, 9.25)
	if !errors.Is(err, ErrNegativeTemperature) {
		t.Errorf("TemperatureFactor(-1): err = %v, want ErrNegativeTemperature", err)
	}
}

func TestNonPositiveTcRejected(t *testing.T) {
	_, err := TemperatureFactor(4.2, 0)
	if !errors.Is(err, ErrNonPositiveTc) {
		t.Errorf("TemperatureFactor with Tc=0: err = %v, want ErrNonPositiveTc", err)
	}
}

func TestTemperatureFactorAppliedInCompute(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, []float64{0}).
		WithTemperature(4.2, 9.25)
	out, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	want := 1 - math.Pow(4.2/9.25, 4)
	if math.Abs(out.TemperatureFactor-want) > 1e-12 {
		t.Errorf("TemperatureFactor = %g, want %g", out.TemperatureFactor, want)
	}
	// ns_eff * lambda^2 must equal m/(mu0*e^2) up to fp noise.
	wantNs := 1.857e28 * want
	ref := si.ElectronMass / (si.Mu0 * wantNs * si.ElectronChargeSquared)
	if math.Abs(out.Lambda*out.Lambda-ref) > si.ToleranceFor(ref) {
		t.Errorf("lambda^2 * ns_eff mismatch: lambda^2 = %g, want %g", out.Lambda*out.Lambda, ref)
	}
}
