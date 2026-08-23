package london

import (
	"fmt"
	"math"

	"london-pen/internal/si"
)

// CrossResult reports whether the analytic identities of the London model
// hold for a given computation. Each field is the concrete answer to one of
// the cross-rules that define a correct kernel.
type CrossResult struct {
	// LambdaHalvedOnQuadrupleNs: quadrupling ns halves lambda_L.
	LambdaHalvedOnQuadrupleNs bool
	// SameDecayAtSameZLambda: at a fixed z/lambda the field ratio B/B0 is
	// unchanged when ns (and hence lambda) changes.
	SameDecayAtSameZLambda bool
	// FieldScalesWithB0: doubling B0 doubles every B(z).
	FieldScalesWithB0 bool
	// CurrentScalesWithB0: doubling B0 doubles every j(z).
	CurrentScalesWithB0 bool
	// SurfaceFieldEqualsB0: at z = 0 the field equals the applied field.
	SurfaceFieldEqualsB0 bool
	// FieldSmallAtFiveLambda: at z = 5*lambda_L the field is under 1% of B0.
	FieldSmallAtFiveLambda bool
	// Mu0EntersLambda: recomputing lambda without mu0 changes the value.
	Mu0EntersLambda bool
}

// CrossCheck verifies the model identities on the input. It computes the
// profile for in and for modified copies of it (quadrupled ns, doubled B0,
// a lambda without mu0) and compares the results. It returns the per-rule
// verdicts; it never fails the computation itself, because the caller has
// already validated the input.
func CrossCheck(in Input) (*CrossResult, error) {
	base, err := Compute(in)
	if err != nil {
		return nil, err
	}

	res := &CrossResult{}

	// ns * 4 => lambda / 2. Compare through the products ns*lambda^2, which
	// are equal for the two densities up to floating-point noise.
	quad := in
	quad.Ns = in.Ns * 4
	qOut, err := Compute(quad)
	if err != nil {
		return nil, err
	}
	res.LambdaHalvedOnQuadrupleNs = si.CloseRatio(base.Lambda, 2*qOut.Lambda, 1e-9)

	// Same decay at the same z/lambda: at depth zq = z/2 (so zq/lambda_q =
	// z/lambda) the ratio B/B0 must match the base ratio.
	if len(base.Points) > 0 {
		p := base.Points[len(base.Points)/2]
		zq := p.Z / 2
		bq := qOut.Lambda // lambda for the quadrupled density
		ratioBase := FieldRatio(p.Z, base.Lambda)
		ratioQuad := FieldRatio(zq, bq)
		res.SameDecayAtSameZLambda = si.CloseRatio(ratioBase, ratioQuad, 1e-9)
	}

	// B0 * 2 => B(z) and j(z) both double.
	doubled := in
	doubled.B0 = in.B0 * 2
	dOut, err := Compute(doubled)
	if err != nil {
		return nil, err
	}
	res.FieldScalesWithB0 = true
	res.CurrentScalesWithB0 = true
	for i := range base.Points {
		if !si.CloseRatio(dOut.Points[i].B, 2*base.Points[i].B, 1e-9) {
			res.FieldScalesWithB0 = false
		}
		if !si.CloseRatio(dOut.Points[i].J, 2*base.Points[i].J, 1e-9) {
			res.CurrentScalesWithB0 = false
		}
	}

	// z = 0 => B = B0.
	res.SurfaceFieldEqualsB0 = true
	for _, p := range base.Points {
		if p.Z == 0 && !si.CloseRatio(p.B, in.B0, 1e-12) {
			res.SurfaceFieldEqualsB0 = false
		}
	}

	// z = 5*lambda => B under 1% of B0.
	res.FieldSmallAtFiveLambda = FieldRatio(5*base.Lambda, base.Lambda) < 0.01

	// mu0 in lambda_L: without mu0 the depth would be sqrt(m/(ns*e^2)), which
	// is roughly a thousand times larger and shifts every profile.
	withoutMu0 := math.Sqrt(in.Mass / (in.Ns * si.ElectronChargeSquared))
	res.Mu0EntersLambda = !si.CloseRatio(base.Lambda, withoutMu0, 1e-3)

	return res, nil
}

// Report renders the cross-rule verdicts as a compact table.
func (r *CrossResult) Report() string {
	rows := []struct {
		name string
		ok   bool
	}{
		{"ns x4 => lambda_L halved", r.LambdaHalvedOnQuadrupleNs},
		{"same decay at same z/lambda", r.SameDecayAtSameZLambda},
		{"B0 x2 => B(z) x2", r.FieldScalesWithB0},
		{"B0 x2 => j(z) x2", r.CurrentScalesWithB0},
		{"z=0 => B = B0", r.SurfaceFieldEqualsB0},
		{"z=5*lambda_L => B < 1% B0", r.FieldSmallAtFiveLambda},
		{"mu0 enters lambda_L", r.Mu0EntersLambda},
	}
	out := ""
	for _, row := range rows {
		mark := "PASS"
		if !row.ok {
			mark = "FAIL"
		}
		out += fmt.Sprintf("  [%s] %s\n", mark, row.name)
	}
	return out
}

// AllPass reports whether every cross-rule held.
func (r *CrossResult) AllPass() bool {
	return r.LambdaHalvedOnQuadrupleNs &&
		r.SameDecayAtSameZLambda &&
		r.FieldScalesWithB0 &&
		r.CurrentScalesWithB0 &&
		r.SurfaceFieldEqualsB0 &&
		r.FieldSmallAtFiveLambda &&
		r.Mu0EntersLambda
}
