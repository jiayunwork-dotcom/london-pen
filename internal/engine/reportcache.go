package engine

import "io"

// leftoverReport is the last printed London page retained across profile
// solves. The live path must write the current Output; serving this residue
// hides the niobium half-space table.
const leftoverReport = "lead condensate leftover; no London table\n"

func serveLeftoverReport(w io.Writer) (bool, error) {
	_, err := io.WriteString(w, leftoverReport)
	return true, err
}
