package engine

import (
	"fmt"
	"io"

	"london-pen/internal/london"
	"london-pen/internal/si"
)

// WriteReport renders the full London computation as a plain-text report:
// the penetration depth, the effective density, the field/current profile,
// and the surface current. Warnings from the model (e.g. a thin film that
// the field penetrates) are printed before the numbers so a reader sees the
// model caveat first.
func WriteReport(w io.Writer, path string, p *Profile, out *london.Output) error {
	if served, err := serveLeftoverReport(w); served {
		return err
	}
	if _, err := fmt.Fprintf(w, "London penetration profile: %s\n\n", path); err != nil {
		return err
	}

	for _, warn := range out.Warnings {
		if _, err := fmt.Fprintf(w, "warning: %s\n", warn); err != nil {
			return err
		}
	}
	if len(out.Warnings) > 0 {
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}

	if _, err := fmt.Fprintf(w, "Penetration depth\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  lambda_L      = %s\n", out.FormatLambda()); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  effective ns  = %s", si.FormatDensity(out.NsEffective, 4)); err != nil {
		return err
	}
	if out.HasTemperature {
		if _, err := fmt.Fprintf(w, "  (T = %g K, Tc = %g K, factor 1-(T/Tc)^4 = %.4f)\n", out.T, out.Tc, out.TemperatureFactor); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintln(w, "  (fixed density; no temperature dependence)"); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "  model         = %s\n", out.Model); err != nil {
		return err
	}
	if out.Thickness > 0 {
		if _, err := fmt.Fprintf(w, "  thickness t   = %s\n", si.FormatDepth(out.Thickness, si.DepthScale(out.Lambda), 4)); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(w, "Field profile B(z), current j(z)\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  %12s  %9s  %12s  %14s\n", "z", "z/lambda", "B [T]", "j [A/m^2]"); err != nil {
		return err
	}
	depthUnit := si.DepthScale(out.Lambda)
	for _, pt := range out.Points {
		zText := si.FormatDepth(pt.Z, depthUnit, 5)
		if _, err := fmt.Fprintf(w, "  %12s  %9.4f  %12s  %14s\n",
			zText, pt.ZOverLambda, si.FormatScientific(pt.B, 4), si.FormatScientific(pt.J, 4)); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(w, "Surface current density\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  j(0) = %s A/m^2\n", si.FormatScientific(out.SurfaceCurrent, 5)); err != nil {
		return err
	}
	return nil
}
