package london

import (
	"math"
	"testing"

	"london-pen/internal/si"
)

func TestFilmSurfaceField(t *testing.T) {
	// The film field at both faces equals B0 regardless of thickness.
	b0 := 0.01
	for _, thickness := range []float64{20e-9, 200e-9} {
		if got := FilmBField(b0, 0, thickness, 39e-9); math.Abs(got-b0) > 1e-15 {
			t.Errorf("FilmBField(z=0, t=%g) = %g, want B0", thickness, got)
		}
		if got := FilmBField(b0, thickness, thickness, 39e-9); math.Abs(got-b0) > 1e-15 {
			t.Errorf("FilmBField(z=t, t=%g) = %g, want B0", thickness, got)
		}
	}
}

func TestFilmCentrePenetration(t *testing.T) {
	// A film thinner than the penetration depth is penetrated: the centre
	// field stays a large fraction of B0.
	lambda := 39e-9
	thin := 20e-9 // ~0.5 lambda
	thick := 400e-9 // ~10 lambda
	if got := FilmCentreFieldRatio(thin, lambda); got < 0.5 {
		t.Errorf("thin film centre ratio = %g, want > 0.5 (field penetrates)", got)
	}
	if got := FilmCentreFieldRatio(thick, lambda); got > 0.1 {
		t.Errorf("thick film centre ratio = %g, want < 0.1 (field screened)", got)
	}
}

func TestFilmReducesToHalfSpace(t *testing.T) {
	// For a very thick film the cosh/sinh solution approaches the
	// semi-infinite exponentials.
	b0 := 0.01
	lambda := 39e-9
	thickness := 400e-9
	for _, z := range []float64{0, 10e-9, 78e-9} {
		bF := FilmBField(b0, z, thickness, lambda)
		bH := BField(b0, z, lambda)
		if math.Abs(bF-bH) > 0.01*math.Abs(bH) {
			t.Errorf("film B at z=%g = %g, want within 1%% of half-space %g", z, bF, bH)
		}
		jF := FilmCurrent(b0, z, thickness, lambda)
		jH := Current(b0, z, lambda)
		if math.Abs(jF-jH) > 0.01*math.Abs(jH) {
			t.Errorf("film j at z=%g = %g, want within 1%% of half-space %g", z, jF, jH)
		}
	}
}

func TestThinFilmModelSelectedAndWarned(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, []float64{0, 10e-9, 50e-9}).
		WithThickness(50e-9)
	out, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute with thin film error: %v", err)
	}
	if out.Model != ModelThinFilm {
		t.Errorf("model = %v, want ModelThinFilm", out.Model)
	}
	if len(out.Warnings) == 0 {
		t.Error("thin film profile produced no warning about field penetration")
	}
}

func TestThickFilmUsesHalfSpaceModel(t *testing.T) {
	in := NewHalfSpace(1.857e28, si.ElectronMass, 0.01, []float64{0}).
		WithThickness(2e-6) // ~50 lambda
	out, err := Compute(in)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	if out.Model != ModelSemiInfinite {
		t.Errorf("model = %v, want ModelSemiInfinite for t >> lambda", out.Model)
	}
}

func TestFilmOutsideRegionUnperturbed(t *testing.T) {
	// Beyond the far face of the film the applied field is uniform again and
	// there is no shielding current.
	b0 := 0.01
	gotB := FilmBField(b0, 1e-6, 50e-9, 39e-9)
	if gotB != b0 {
		t.Errorf("FilmBField beyond film = %g, want B0 = %g", gotB, b0)
	}
	if gotJ := FilmCurrent(b0, 1e-6, 50e-9, 39e-9); gotJ != 0 {
		t.Errorf("FilmCurrent beyond film = %g, want 0", gotJ)
	}
}
