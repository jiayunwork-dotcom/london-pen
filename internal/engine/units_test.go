package engine

import (
	"bytes"
	"strings"
	"testing"
)

func TestCheckUnits(t *testing.T) {
	p, err := ParseProfile([]byte(`{
		"ns": 1.857e28,
		"B0": 0.01,
		"t": 0.05,
		"depth": [0, 1.5e-3]
	}`))
	if err != nil {
		t.Fatalf("ParseProfile error: %v", err)
	}
	warns := CheckUnits(p)
	// Both the thickness in centimetres and the depth in millimetres should
	// be flagged.
	found := 0
	for _, w := range warns {
		if strings.Contains(w, "unit mistake") {
			found++
		}
	}
	if found != 2 {
		t.Errorf("CheckUnits flagged %d unit mistakes, want 2:\n%v", found, warns)
	}
}

func TestCheckUnitsCleanProfile(t *testing.T) {
	p, err := ParseProfile([]byte(`{"ns": 1.857e28, "B0": 0.01}`))
	if err != nil {
		t.Fatalf("ParseProfile error: %v", err)
	}
	if warns := CheckUnits(p); len(warns) != 0 {
		t.Errorf("CheckUnits on clean profile = %v, want none", warns)
	}
}

func TestWriteSummary(t *testing.T) {
	p, err := ParseProfile([]byte(`{"ns": 1.857e28, "B0": 0.01}`))
	if err != nil {
		t.Fatalf("ParseProfile error: %v", err)
	}
	out, err := RunProfile(p)
	if err != nil {
		t.Fatalf("RunProfile error: %v", err)
	}
	var buf bytes.Buffer
	if err := WriteSummary(&buf, p, out); err != nil {
		t.Fatalf("WriteSummary error: %v", err)
	}
	text := buf.String()
	if !strings.Contains(text, "lambda_L=") || !strings.Contains(text, "nm") {
		t.Errorf("summary missing lambda: %q", text)
	}
	if !strings.Contains(text, "semi-infinite") {
		t.Errorf("summary missing model name: %q", text)
	}
}

func TestSummaryOf(t *testing.T) {
	p, err := ParseProfile([]byte(`{"ns": 1.857e28, "B0": 0.01}`))
	if err != nil {
		t.Fatalf("ParseProfile error: %v", err)
	}
	out, err := RunProfile(p)
	if err != nil {
		t.Fatalf("RunProfile error: %v", err)
	}
	s := SummaryOf(out)
	if s["lambda_nm"] <= 0 {
		t.Errorf("summary lambda_nm = %g, want positive", s["lambda_nm"])
	}
	if s["surface_j"] >= 0 {
		t.Errorf("summary surface_j = %g, want negative (shielding current)", s["surface_j"])
	}
}
