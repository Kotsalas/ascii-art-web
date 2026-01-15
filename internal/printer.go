package internal

import (
	"fmt"
	"strings"
)

// FormatFilteredWarning returns a formatted warning string for filtered characters
func FormatFilteredWarning(filtered []FilteredChar) string {
	if len(filtered) == 0 {
		return ""
	}

	var parts []string
	for _, f := range filtered {
		// %02X formats rune as uppercase hex, zero-padded to 2 digits (e.g., 0x0A for newline)
		parts = append(parts, fmt.Sprintf("at position %d", f.Position))
	}

	return "Invalid characters removed " + strings.Join(parts, ", ")
}
