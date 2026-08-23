// Command london-pen computes the London penetration depth and the field and
// current profiles of a superconductor from a JSON profile. All physics lives
// in internal/london; this file only wires the command line to it.
//
// Examples:
//
//	go run . profile example/nb-film.json
//	go run . help
package main

import (
	"fmt"
	"os"

	"london-pen/internal/engine"
)

func main() {
	if err := engine.Run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
