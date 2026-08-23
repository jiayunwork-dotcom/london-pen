package engine

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"london-pen/internal/si"
)

func validJSON() []byte {
	return []byte(`{
		"ns": 1.857e28,
		"B0": 0.01,
		"depth": [0, 39e-9]
	}`)
}

func TestParseProfileValid(t *testing.T) {
	p, err := ParseProfile(validJSON())
	if err != nil {
		t.Fatalf("ParseProfile error: %v", err)
	}
	if p.NsValue() != 1.857e28 {
		t.Errorf("Ns = %g, want 1.857e28", p.NsValue())
	}
	if p.MassValue() != si.ElectronMass {
		t.Errorf("Mass = %g, want electron mass %g (default)", p.MassValue(), si.ElectronMass)
	}
	if *p.B0 != 0.01 {
		t.Errorf("B0 = %g, want 0.01", *p.B0)
	}
	if len(p.Depths) != 2 {
		t.Errorf("len(Depths) = %d, want 2", len(p.Depths))
	}
}

func TestParseProfileMissingB0(t *testing.T) {
	body := `{"ns": 1.857e28}`
	_, err := ParseProfile([]byte(body))
	if err == nil || !strings.Contains(err.Error(), "B0") {
		t.Errorf("ParseProfile without B0: err = %v, want error mentioning B0", err)
	}
}

func TestParseProfileMissingNs(t *testing.T) {
	body := `{"B0": 0.01}`
	_, err := ParseProfile([]byte(body))
	if err == nil || !strings.Contains(err.Error(), "ns") {
		t.Errorf("ParseProfile without ns: err = %v, want error mentioning ns", err)
	}
}

func TestParseProfileNonPositiveNs(t *testing.T) {
	for _, ns := range []float64{0, -1e28} {
		body := `{"ns": ` + itoa(ns) + `, "B0": 0.01}`
		_, err := ParseProfile([]byte(body))
		if err == nil {
			t.Errorf("ParseProfile with ns=%g: expected error, got nil", ns)
		}
	}
}

func TestParseProfileNegativeDepth(t *testing.T) {
	body := `{"ns": 1.857e28, "B0": 0.01, "depth": [0, -5e-9]}`
	_, err := ParseProfile([]byte(body))
	if err == nil || !strings.Contains(err.Error(), "depth") {
		t.Errorf("ParseProfile with negative depth: err = %v, want depth error", err)
	}
}

func TestParseProfileNonPositiveMass(t *testing.T) {
	body := `{"ns": 1.857e28, "B0": 0.01, "m": -1}`
	_, err := ParseProfile([]byte(body))
	if err == nil || !strings.Contains(err.Error(), "m") {
		t.Errorf("ParseProfile with m<=0: err = %v, want error mentioning m", err)
	}
}

func TestParseProfileTemperaturePairRequired(t *testing.T) {
	body := `{"ns": 1.857e28, "B0": 0.01, "T": 4.2}`
	_, err := ParseProfile([]byte(body))
	if err == nil || !strings.Contains(err.Error(), "Tc") {
		t.Errorf("ParseProfile with T only: err = %v, want error about needing Tc", err)
	}
}

func TestParseProfileInvalidJSON(t *testing.T) {
	_, err := ParseProfile([]byte(`{"ns": `))
	if err == nil || !strings.Contains(err.Error(), "JSON") {
		t.Errorf("ParseProfile with broken JSON: err = %v, want JSON error", err)
	}
}

func TestDefaultDepthsAreRelative(t *testing.T) {
	// The default grid is stated in units of lambda_L.
	grid := DefaultDepths()
	want := []float64{0, 0.5, 1, 2, 5}
	if len(grid) != len(want) {
		t.Fatalf("DefaultDepths length = %d, want %d", len(grid), len(want))
	}
	for i, v := range grid {
		if v != want[i] {
			t.Errorf("DefaultDepths[%d] = %g, want %g", i, v, want[i])
		}
	}
}

func TestResolveRelativeDepths(t *testing.T) {
	depths, err := ResolveRelativeDepths(40e-9)
	if err != nil {
		t.Fatalf("ResolveRelativeDepths error: %v", err)
	}
	if math.Abs(depths[1]-20e-9) > 1e-18 {
		t.Errorf("ResolveRelativeDepths[1] = %g, want 20e-9 (0.5*40nm)", depths[1])
	}
	if math.Abs(depths[4]-200e-9) > 1e-18 {
		t.Errorf("ResolveRelativeDepths[4] = %g, want 200e-9 (5*40nm)", depths[4])
	}
}

func itoa(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}
