package london

import (
	"math"
	"testing"

	"london-pen/internal/si"
)

func TestShieldingRatioHalfSpace(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01,
		[]float64{0, 5 * 39e-9})
	out, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	ratio := out.ShieldingRatio()
	if ratio > 0.01 {
		t.Errorf("ShieldingRatio at 5*lambda = %g, want < 0.01 (field screened)", ratio)
	}
}

func TestCentreEfficiency(t *testing.T) {
	// A very thin film is barely screened; a thick one is nearly fully
	// screened.
	thin := CentreEfficiency(20e-9, 39e-9)
	if thin > 0.5 {
		t.Errorf("thin film centre efficiency = %g, want < 0.5", thin)
	}
	thick := CentreEfficiency(400e-9, 39e-9)
	if thick < 0.9 {
		t.Errorf("thick film centre efficiency = %g, want > 0.9", thick)
	}
}

func TestFormulaForSemiInfinite(t *testing.T) {
	f := FormulaFor(ModelSemiInfinite)
	b := f.Field(39e-9, 39e-9, 0)
	if math.Abs(b-math.Exp(-1)) > 1e-9 {
		t.Errorf("formula field at z=lambda = %g, want 1/e = %g", b, math.Exp(-1))
	}
	j := f.Current(0, 39e-9, 0)
	want := -1 / (si.Mu0 * 39e-9)
	if math.Abs(j-want) > si.ToleranceFor(want) {
		t.Errorf("formula current at z=0 = %g, want %g", j, want)
	}
}

func TestFormulaForThinFilm(t *testing.T) {
	f := FormulaFor(ModelThinFilm)
	b := f.Field(0, 39e-9, 100e-9)
	if math.Abs(b-1) > 1e-12 {
		t.Errorf("film formula field at surface = %g, want 1 (B0)", b)
	}
}

func TestConsistencyErrors(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01,
		[]float64{0, 39e-9, 78e-9})
	out, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	if errs := out.ConsistencyErrors(); len(errs) != 0 {
		t.Errorf("self-consistent output reported errors: %v", errs)
	}
}

func TestOutputFieldAt(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, []float64{0})
	out, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	// FieldAt returns B/B0 for a half-space profile.
	got := out.FieldAt(out.Lambda)
	if math.Abs(got-math.Exp(-1)) > 1e-9 {
		t.Errorf("FieldAt(lambda) = %g, want 1/e", got)
	}
}

func TestSurfaceFieldErrorZero(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, []float64{0, 10e-9})
	out, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	if err := out.SurfaceFieldError(); err != 0 {
		t.Errorf("SurfaceFieldError = %g, want 0 at z=0", err)
	}
}
