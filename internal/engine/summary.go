package engine

import (
	"fmt"
	"io"

	"london-pen/internal/london"
	"london-pen/internal/si"
)

// WriteSummary prints a compact one-line summary of a computation, aimed at
// scripts that need the headline numbers without the full profile table. The
// full report stays the canonical output; this is purely a convenience for
// piping into grep or a monitoring line.
func WriteSummary(w io.Writer, p *Profile, out *london.Output) error {
	lambda := si.MetresToNanometres(out.Lambda)
	_, err := fmt.Fprintf(w,
		"lambda_L=%.6g nm  ns_eff=%s  j(0)=%s A/m^2  model=%s  warnings=%d\n",
		lambda,
		si.FormatDensity(out.NsEffective, 3),
		si.FormatScientific(out.SurfaceCurrent, 4),
		out.ModelName(),
		len(out.Warnings),
	)
	return err
}

// SummaryOf returns the fields WriteSummary prints, as named values, for
// callers that want the numbers rather than the text.
func SummaryOf(out *london.Output) map[string]float64 {
	return map[string]float64{
		"lambda_nm":      si.MetresToNanometres(out.Lambda),
		"lambda_m":       out.Lambda,
		"ns_effective":   out.NsEffective,
		"surface_j":      out.SurfaceCurrent,
		"warning_count":  float64(len(out.Warnings)),
		"shielding":      out.ShieldingRatio(),
	}
}

// WriteExampleDocs prints the shipped example profiles and their intended
// use. It exists so `london-pen help` can point at concrete inputs without
// duplicating the README's example section.
func WriteExampleDocs(w io.Writer) error {
	_, err := fmt.Fprintf(w, "Shipped examples:\n")
	if err != nil {
		return err
	}
	for _, p := range ExamplePaths() {
		if _, err := fmt.Fprintf(w, "  %s   (niobium film, 4.2 K)\n", p); err != nil {
			return err
		}
	}
	return nil
}
