package london

import (
	"errors"
	"math"
	"testing"

	"london-pen/internal/si"
)

// TestNsScale uses the niobium numbers from example/nb-film.json: the
// penetration depth must come out in the tens-of-nanometres range.
func TestNsScale(t *testing.T) {
	lambda, err := Lambda(1.857e28, si.ElectronMass)
	if err != nil {
		t.Fatalf("Lambda(niobium ns) error: %v", err)
	}
	if lambda < 30e-9 || lambda > 100e-9 {
		t.Errorf("lambda_L = %g m, want tens of nanometres for niobium density", lambda)
	}
}

func TestLambdaHalvesOnQuadrupleNs(t *testing.T) {
	ns := 1.857e28
	lam1, err := Lambda(ns, si.ElectronMass)
	if err != nil {
		t.Fatalf("Lambda(ns) error: %v", err)
	}
	lam4, err := Lambda(4*ns, si.ElectronMass)
	if err != nil {
		t.Fatalf("Lambda(4ns) error: %v", err)
	}
	if math.Abs(lam4*2-lam1) > si.ToleranceFor(lam1) {
		t.Errorf("lambda(4ns) = %g, want lambda(ns)/2 = %g", lam4, lam1/2)
	}
}

// TestMu0EntersLambda is the deep rule: dropping mu0 from the denominator
// shrinks lambda by about three orders of magnitude (mu0 ~ 1.26e-6 is less
// than one, and it sits inside the square root), shifting every profile.
func TestMu0EntersLambda(t *testing.T) {
	ns := 1.857e28
	withMu0, err := Lambda(ns, si.ElectronMass)
	if err != nil {
		t.Fatalf("Lambda error: %v", err)
	}
	withoutMu0 := math.Sqrt(si.ElectronMass / (ns * si.ElectronChargeSquared))
	ratio := withMu0 / withoutMu0
	if ratio < 100 || ratio > 10000 {
		t.Errorf("lambda(with mu0)/lambda(without mu0) = %g, want ~1e3: mu0 must enter lambda_L", ratio)
	}
}

func TestSurfaceFieldEqualsB0(t *testing.T) {
	b0 := 0.01
	lambda := 39e-9
	if got := BField(b0, 0, lambda); math.Abs(got-b0) > 1e-15 {
		t.Errorf("B(0) = %g, want B0 = %g", got, b0)
	}
	out, err := Compute(NewHalfSpace(1.857e28, si.ElectronMass, b0, []float64{0, 5e-8}))
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	if out.Points[0].B != b0 {
		t.Errorf("profile B at z=0 = %g, want B0 = %g", out.Points[0].B, b0)
	}
}

func TestFieldSmallAtFiveLambda(t *testing.T) {
	lambda := 39e-9
	b0 := 0.01
	got := BField(b0, 5*lambda, lambda)
	if got > 0.01*b0 {
		t.Errorf("B(5*lambda) = %g, want under 1%% of B0 = %g", got, 0.01*b0)
	}
}

func TestDecayRatioOnlyDependsOnZOverLambda(t *testing.T) {
	// At a fixed z/lambda the ratio B/B0 is identical for any ns: lambda
	// cancels out of exp(-z/lambda).
	r1 := FieldRatio(2, 1) // z/lambda = 2
	r2 := FieldRatio(1, 0.5)
	if math.Abs(r1-r2) > 1e-12 {
		t.Errorf("field ratio differs at equal z/lambda: %g vs %g", r1, r2)
	}
}

func TestFieldAndCurrentScaleWithB0(t *testing.T) {
	lambda := 39e-9
	for _, z := range []float64{0, 10e-9, 78e-9} {
		b1 := BField(0.01, z, lambda)
		b2 := BField(0.02, z, lambda)
		if math.Abs(b2-2*b1) > si.ToleranceFor(b1) {
			t.Errorf("B(z) does not double with B0 at z=%g: %g vs 2*%g", z, b2, b1)
		}
		j1 := Current(0.01, z, lambda)
		j2 := Current(0.02, z, lambda)
		if math.Abs(j2-2*j1) > si.ToleranceFor(j1) {
			t.Errorf("j(z) does not double with B0 at z=%g: %g vs 2*%g", z, j2, j1)
		}
	}
}

func TestNegativeNsRejected(t *testing.T) {
	for _, ns := range []float64{0, -1e28} {
		_, err := Lambda(ns, si.ElectronMass)
		if !errors.Is(err, ErrNonPositiveNs) {
			t.Errorf("Lambda(%g): err = %v, want ErrNonPositiveNs", ns, err)
		}
	}
}

func TestNegativeMassRejected(t *testing.T) {
	_, err := Lambda(1.857e28, 0)
	if !errors.Is(err, ErrNonPositiveMass) {
		t.Errorf("Lambda with m=0: err = %v, want ErrNonPositiveMass", err)
	}
}

func TestMissingB0Rejected(t *testing.T) {
	in := Input{Ns: 1.857e28, Mass: si.ElectronMass} // HasB0 false
	_, err := Compute(in)
	if !errors.Is(err, ErrMissingB0) {
		t.Errorf("Compute without B0: err = %v, want ErrMissingB0", err)
	}
}

func TestNegativeDepthRejected(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, []float64{0, -5e-9})
	_, err := Compute(in)
	if !errors.Is(err, ErrNegativeDepth) {
		t.Errorf("Compute with negative depth: err = %v, want ErrNegativeDepth", err)
	}
}

func TestNegativeThicknessRejected(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, []float64{0}).WithThickness(-1e-8)
	_, err := Compute(in)
	if !errors.Is(err, ErrNegativeThickness) {
		t.Errorf("Compute with negative thickness: err = %v, want ErrNegativeThickness", err)
	}
}

func TestSurfaceCurrentSignAndMagnitude(t *testing.T) {
	b0 := 0.01
	lambda := 39e-9
	// j(0) = -B0/(mu0*lambda): negative, and of order 1e11 A/m^2 at these
	// scales.
	got := SurfaceCurrent(b0, lambda)
	want := -b0 / (si.Mu0 * lambda)
	if math.Abs(got-want) > si.ToleranceFor(want) {
		t.Errorf("j(0) = %g, want %g", got, want)
	}
}
