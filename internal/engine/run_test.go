package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTempProfile writes a profile to a temp file and returns its path.
func writeTempProfile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profile.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("writing temp profile: %v", err)
	}
	return path
}

func TestRunProfileSuccess(t *testing.T) {
	path := writeTempProfile(t, `{
		"ns": 1.857e28,
		"B0": 0.01,
		"depth": [0, 39e-9, 195e-9]
	}`)
	var out, errBuf bytes.Buffer
	if err := Run([]string{"profile", path}, &out, &errBuf); err != nil {
		t.Fatalf("Run(profile) error: %v", err)
	}
	text := out.String()
	for _, want := range []string{"lambda_L", "nm", "z/lambda", "j(0)", "semi-infinite"} {
		if !strings.Contains(text, want) {
			t.Errorf("report missing %q:\n%s", want, text)
		}
	}
	if errBuf.Len() != 0 {
		t.Errorf("stderr not empty on success: %q", errBuf.String())
	}
}

func TestRunProfileWithTempProfile(t *testing.T) {
	path := writeTempProfile(t, `{
		"ns": 1.857e28,
		"B0": 0.01,
		"T": 4.2,
		"Tc": 9.25
	}`)
	var out, errBuf bytes.Buffer
	if err := Run([]string{"profile", path}, &out, &errBuf); err != nil {
		t.Fatalf("Run(profile with T) error: %v", err)
	}
	// No depth list: the relative grid 0..5*lambda must be present.
	text := out.String()
	if !strings.Contains(text, "factor") || !strings.Contains(text, "0.9575") {
		t.Errorf("temperature factor missing from report:\n%s", text)
	}
}

func TestRunProfileMissingFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := Run([]string{"profile", filepath.Join(t.TempDir(), "nope.json")}, &out, &errBuf)
	if err == nil {
		t.Fatal("Run(profile missing file): expected error, got nil")
	}
	if !strings.Contains(err.Error(), "reading profile") {
		t.Errorf("err = %q, want reading-profile error", err)
	}
}

func TestRunProfileInvalidInput(t *testing.T) {
	path := writeTempProfile(t, `{"ns": 0, "B0": 0.01}`)
	var out, errBuf bytes.Buffer
	err := Run([]string{"profile", path}, &out, &errBuf)
	if err == nil {
		t.Fatal("Run(profile ns=0): expected error, got nil")
	}
	if !strings.Contains(err.Error(), "ns") {
		t.Errorf("err = %q, want error mentioning ns", err)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := Run([]string{"frobnicate"}, &out, &errBuf)
	if err == nil {
		t.Fatal("Run(unknown command): expected error, got nil")
	}
	if !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("err = %q, want unknown-command error", err)
	}
}

func TestRunNoArguments(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := Run(nil, &out, &errBuf)
	if err == nil {
		t.Fatal("Run(nil): expected error, got nil")
	}
	if errBuf.Len() == 0 {
		t.Error("Run(nil) wrote nothing to stderr; usage should be shown")
	}
}

func TestRunHelp(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := Run([]string{"help"}, &out, &errBuf); err != nil {
		t.Fatalf("Run(help) error: %v", err)
	}
	if !strings.Contains(out.String(), "london-pen profile") {
		t.Errorf("help text missing profile usage:\n%s", out.String())
	}
}

func TestRunProfileBadArgumentCount(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := Run([]string{"profile"}, &out, &errBuf)
	if err == nil {
		t.Fatal("Run(profile without file): expected error, got nil")
	}
}

func TestToInputResolvesDefaultGrid(t *testing.T) {
	p, err := ParseProfile([]byte(`{"ns": 1.857e28, "B0": 0.01}`))
	if err != nil {
		t.Fatalf("ParseProfile error: %v", err)
	}
	in, err := ToInput(p)
	if err != nil {
		t.Fatalf("ToInput error: %v", err)
	}
	if len(in.Depths) != 5 {
		t.Fatalf("len(Depths) = %d, want 5 default grid points", len(in.Depths))
	}
	if in.Depths[0] != 0 {
		t.Errorf("Depths[0] = %g, want 0", in.Depths[0])
	}
	if in.Depths[4] <= 0 {
		t.Errorf("Depths[4] = %g, want positive (5*lambda)", in.Depths[4])
	}
}
