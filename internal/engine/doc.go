// Package engine wires the London kernel to the command line. It owns the
// profile JSON schema, the subcommand dispatch (london-pen profile <file>),
// and the human-readable report. No physics lives here: the kernel in
// internal/london does the computation, and this package only translates
// between profile files, london.Input values and printed tables.
//
// Every failure path returns an error instead of writing a partial report:
// a missing command, an unknown subcommand, a malformed profile, a profile
// that violates a kernel constraint, or an unreadable file all surface as an
// error that main turns into stderr output and a non-zero exit code.
package engine
