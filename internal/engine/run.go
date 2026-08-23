package engine

import (
	"fmt"
	"io"

	"london-pen/internal/london"
)

// Run dispatches a command line to the right handler. It writes only to the
// provided writers and returns an error for every invalid invocation; main
// prints that error to stderr and exits non-zero. No output is written on
// the error path, so a script can distinguish success from failure by
// looking at either the exit code or the output.
func Run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, Usage())
		return fmt.Errorf("missing command; run \"london-pen help\" for usage")
	}
	switch args[0] {
	case "help", "-h", "--help":
		_, err := io.WriteString(stdout, Usage())
		return err
	case "profile":
		if len(args) != 2 {
			fmt.Fprint(stderr, Usage())
			return fmt.Errorf("profile requires exactly one argument: london-pen profile <profile.json>")
		}
		p, err := LoadProfile(args[1])
		if err != nil {
			return err
		}
		in, err := ToInput(p)
		if err != nil {
			return err
		}
		out, err := london.Compute(in)
		if err != nil {
			return err
		}
		if err := WriteReport(stdout, args[1], p, out); err != nil {
			return err
		}
		return AppendSelfCheck(stdout, in)
	default:
		fmt.Fprint(stderr, Usage())
		return fmt.Errorf("unknown command %q; run \"london-pen help\" for usage", args[0])
	}
}
