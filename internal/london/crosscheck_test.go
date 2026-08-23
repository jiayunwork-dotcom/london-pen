package london

import (
	"testing"

	"london-pen/internal/si"
)

// TestCrossRulesPass runs the kernel's own cross-rule checker on a niobium
// scale input: every analytic identity must hold on real numbers, not just
// in the formulas.
func TestCrossRulesPass(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01,
		[]float64{0, 10e-9, 39e-9, 78e-9, 195e-9})
	res, err := CrossCheck(in)
	if err != nil {
		t.Fatalf("CrossCheck error: %v", err)
	}
	if !res.AllPass() {
		t.Errorf("cross rules failed:\n%s", res.Report())
	}
}

func TestCrossRulesWithTemperature(t *testing.T) {
	// The identities must survive the temperature factor changing ns_eff.
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01,
		[]float64{0, 5e-8}).
		WithTemperature(4.2, 9.25)
	res, err := CrossCheck(in)
	if err != nil {
		t.Fatalf("CrossCheck error: %v", err)
	}
	if !res.AllPass() {
		t.Errorf("cross rules failed with temperature:\n%s", res.Report())
	}
}

func TestCrossRulesThinFilm(t *testing.T) {
	// The half-space identities are exactly the thin-film model's thick
	// limit; for a very thick film they must hold within tolerance.
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01,
		[]float64{0, 20e-9}).
		WithThickness(5e-6)
	res, err := CrossCheck(in)
	if err != nil {
		t.Fatalf("CrossCheck error: %v", err)
	}
	if !res.AllPass() {
		t.Errorf("cross rules failed for thick film:\n%s", res.Report())
	}
}

func TestComputeSortsPointsByDepth(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01,
		[]float64{50e-9, 0, 10e-9})
	out, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	for i := 1; i < len(out.Points); i++ {
		if out.Points[i].Z < out.Points[i-1].Z {
			t.Fatalf("points not sorted by depth: index %d has Z=%g after Z=%g",
				i, out.Points[i].Z, out.Points[i-1].Z)
		}
	}
	if out.Points[0].Z != 0 {
		t.Errorf("first point Z = %g, want 0", out.Points[0].Z)
	}
}

func TestDefaultDepthFreeCompute(t *testing.T) {
	// Compute with no depths at all must succeed and produce a valid lambda.
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, nil)
	out, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute with nil depths error: %v", err)
	}
	if len(out.Points) != 0 {
		t.Errorf("len(Points) = %d, want 0 for empty depth list", len(out.Points))
	}
	if out.Lambda <= 0 {
		t.Errorf("lambda = %g, want positive", out.Lambda)
	}
}
