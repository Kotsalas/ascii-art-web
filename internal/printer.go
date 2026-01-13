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
		parts = append(parts, fmt.Sprintf("'\\x%02X' at position %d", f.Char, f.Position))
	}

	return "Characters removed: " + strings.Join(parts, ", ")
}
