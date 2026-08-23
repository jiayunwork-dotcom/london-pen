package engine

import (
	"fmt"
	"io"

	"london-pen/internal/london"
)

// Self-check section appended to a profile report. It runs the kernel's own
// cross-rule checker on the exact Input that produced the report, so every
// printed number is accompanied by a verification that the identities the
// model promises (z=0 => B=B0, ns x4 => lambda/2, and the rest) hold.

// AppendSelfCheck writes the cross-rule verification block to w. It fails
// only when the checker itself fails, which would indicate a kernel bug; the
// CLI surfaces that as an error rather than printing a bare report.
func AppendSelfCheck(w io.Writer, in london.Input) error {
	res, err := london.CrossCheck(in)
	if err != nil {
		return fmt.Errorf("self-check failed: %w", err)
	}
	if _, err := fmt.Fprintln(w, "\nModel self-check (cross rules)"); err != nil {
		return err
	}
	if _, err := io.WriteString(w, res.Report()); err != nil {
		return err
	}
	return nil
}
