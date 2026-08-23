package si

import (
	"math"
	"testing"
)

func TestMu0Constant(t *testing.T) {
	// 4*pi*1e-7 is the defining value of the vacuum permeability.
	want := 4 * math.Pi * 1e-7
	if math.Abs(Mu0-want) > 1e-12 {
		t.Errorf("Mu0 = %g, want %g", Mu0, want)
	}
	if ElectronChargeSquared != ElectronCharge*ElectronCharge {
		t.Errorf("ElectronChargeSquared = %g, want %g", ElectronChargeSquared, ElectronCharge*ElectronCharge)
	}
}

func TestLengthConversions(t *testing.T) {
	cases := []struct {
		name  string
		m     float64
		round float64
	}{
		{"one nanometre", 1e-9, 1},
		{"thirty-nine nanometres", 39e-9, 39},
		{"zero", 0, 0},
		{"micron", 1e-6, 1000},
	}
	for _, c := range cases {
		nm := MetresToNanometres(c.m)
		if math.Abs(nm-c.round) > 1e-9 {
			t.Errorf("%s: MetresToNanometres(%g) = %g, want %g", c.name, c.m, nm, c.round)
		}
		back := NanometresToMetres(nm)
		if math.Abs(back-c.m) > 1e-18 {
			t.Errorf("%s: round trip = %g, want %g", c.name, back, c.m)
		}
	}
}

func TestDepthScale(t *testing.T) {
	if DepthScale(39e-9) != "nm" {
		t.Errorf("DepthScale(39nm) = %q, want nm", DepthScale(39e-9))
	}
	if DepthScale(2e-7) != "um" {
		t.Errorf("DepthScale(200nm) = %q, want um", DepthScale(2e-7))
	}
}

func TestFieldConversions(t *testing.T) {
	// 1 tesla is 10^4 gauss and 10^3 millitesla.
	if got := TeslaToGauss(1); math.Abs(got-1e4) > 1e-9 {
		t.Errorf("TeslaToGauss(1) = %g, want 10000", got)
	}
	if got := TeslaToMillitesla(0.01); math.Abs(got-10) > 1e-12 {
		t.Errorf("TeslaToMillitesla(0.01) = %g, want 10", got)
	}
	if v, u := DisplayField(0.01); u != "mT" || math.Abs(v-10) > 1e-9 {
		t.Errorf("DisplayField(0.01) = (%g, %q), want (10, mT)", v, u)
	}
	if v, u := DisplayField(1e-5); u != "G" || math.Abs(v-0.1) > 1e-9 {
		t.Errorf("DisplayField(1e-5) = (%g, %q), want (0.1, G)", v, u)
	}
}

func TestDensityConversions(t *testing.T) {
	// 1.857e28 /m^3 is about 1.857e22 /cm^3, the niobium scale.
	got := DensityPerCCM(1.857e28)
	want := 1.857e22
	if math.Abs(got/want-1) > 1e-9 {
		t.Errorf("DensityPerCCM(1.857e28) = %g, want %g", got, want)
	}
}

func TestFormatScientific(t *testing.T) {
	cases := []struct {
		v      float64
		digits int
		want   string
	}{
		{0, 4, "0"},
		{3.98524e-8, 4, "3.985e-08"},
		{1.0, 4, "1.000e+00"},
		{-1.9968e11, 5, "-1.9968e+11"},
		{9.9999e2, 3, "1.00e+03"}, // mantissa carry pushes the exponent
	}
	for _, c := range cases {
		got := FormatScientific(c.v, c.digits)
		if got != c.want {
			t.Errorf("FormatScientific(%g, %d) = %q, want %q", c.v, c.digits, got, c.want)
		}
	}
}

func TestApproxEqual(t *testing.T) {
	if !ApproxEqual(1.0, 1.0+1e-10) {
		t.Error("ApproxEqual rejected a value within tolerance")
	}
	if ApproxEqual(1.0, 1.5) {
		t.Error("ApproxEqual accepted 1.0 and 1.5 as equal")
	}
	if !Finite(1.0) || Finite(math.Inf(1)) || Finite(math.NaN()) {
		t.Error("Finite misclassified NaN or infinity")
	}
}
