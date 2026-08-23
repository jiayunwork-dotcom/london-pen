package si

import (
	"strings"
)

// Table layout helpers for the report writer. The B(z) table uses fixed
// columns so numbers line up across rows; keeping the padding here means the
// report code itself only describes content, never geometry.

// PadLeft right-aligns a cell to a width with leading spaces.
func PadLeft(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return strings.Repeat(" ", width-len(s)) + s
}

// PadRight left-aligns a cell to a width with trailing spaces.
func PadRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

// HeaderRow joins column names into one header line, right-aligned to the
// same widths as the data rows they label.
func HeaderRow(names []string, widths []int) string {
	if len(names) != len(widths) {
		return ""
	}
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = PadLeft(n, widths[i])
	}
	return "  " + strings.Join(parts, "  ")
}

// Separator renders a horizontal rule of total width width, used to delimit
// the header from the data rows of a table.
func Separator(width int) string {
	if width < 1 {
		return ""
	}
	return strings.Repeat("-", width)
}

// JoinRow joins already-formatted cells with the same two-space gutter the
// header uses.
func JoinRow(cells ...string) string {
	return "  " + strings.Join(cells, "  ")
}
