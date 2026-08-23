package engine

import (
	"strings"
)

// Usage returns the command-line help text. The profile subcommand is the
// only computation entry point; the relative depth grid and the SI unit
// conventions are documented here so the tool is usable without reading the
// README.
func Usage() string {
	return strings.Join([]string{
		"london-pen computes the London penetration depth and field/current",
		"profiles of a superconductor from a JSON profile.",
		"",
		"Usage:",
		"  london-pen profile <profile.json>   compute lambda_L, B(z) and j(z)",
		"  london-pen help                     show this help",
		"",
		commandUsage("profile"),
	}, "\n")
}

// commandUsage returns the detailed documentation block for one subcommand.
func commandUsage(cmd string) string {
	switch cmd {
	case "profile":
		return strings.Join([]string{
			"A profile is a JSON document with SI quantities:",
			"",
			`  {`,
			`    "ns": 1.857e28,               required; superconducting density, /m^3`,
			`    "B0": 0.01,                   required; surface field, T`,
			`    "m": 9.1093837015e-31,        optional; carrier mass, kg (default: electron)`,
			`    "t": 50e-9,                   optional; film thickness, m (default: half-space)`,
			`    "T": 4.2,                     optional; temperature, K (needs Tc)`,
			`    "Tc": 9.25,                   optional; critical temperature, K (needs T)`,
			`    "depth": [0, 39e-9, 195e-9]   optional; depths from the surface, m`,
			`                                  (default: 0, 0.5, 1, 2, 5 lambda_L)`,
			`  }`,
			"",
			"Examples:",
			"  london-pen profile example/nb-film.json",
			"",
		}, "\n")
	default:
		return "unknown command"
	}
}

// ExamplePaths lists the example profiles shipped with the repository. The
// CLI uses it only for documentation; the examples themselves are loaded
// through the same LoadProfile path as any user file.
func ExamplePaths() []string {
	return []string{
		"example/nb-film.json",
	}
}
