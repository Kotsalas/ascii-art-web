package internal

import (
	"fmt"
	"strings"
)

// formatChar returns a displayable representation of a rune.
// Printable Unicode characters are shown directly; control characters use escape notation.
func formatChar(r rune) string {
	switch r {
	case '\n':
		return `\n`
	case '\t':
		return `\t`
	case '\r':
		return `\r`
	case 0:
		return `\0`
	}
	// Other control characters (0-31, 127) get hex notation
	if r < 32 || r == 127 {
		return fmt.Sprintf("0x%02X", r)
	}
	// Printable Unicode (emojis, extended chars) shown directly
	return string(r)
}

// FormatFilteredWarning returns a formatted warning string for filtered characters
func FormatFilteredWarning(filtered []FilteredChar) string {
	if len(filtered) == 0 {
		return ""
	}

	var parts []string
	for _, f := range filtered {
		parts = append(parts, fmt.Sprintf("'%s' at position %d", formatChar(f.Char), f.Position))
	}

	return "Invalid characters removed: " + strings.Join(parts, ", ")
}
