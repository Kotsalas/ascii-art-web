package internal

import "strings"

func GenerateArt(text string, lines []string) string {
	charHeight := 9                             // Each char in font file spans 9 lines (8 art + 1 separator)
	var sb strings.Builder
	inputLines := strings.SplitSeq(text, "\\n") // Split on literal "\\n" (escaped newline from frontend JS)

	for line := range inputLines {
		if line == "" { // Empty line = user typed explicit newline, preserve as blank row
			sb.WriteByte('\n')
			continue
		}
		for row := 0; row < charHeight-1; row++ { // -1 because 9th line is separator, not displayed
			var rowContent strings.Builder
			for _, ch := range line {
				value := int(ch)
				if value < 32 || value > 126 { // Skip non-printable (should be filtered, but defensive)
					continue
				}

				// Lookup: (ASCII - 32) * 9 gives block start; space (32) is first char in font
				blockStart := (value - 32) * charHeight
				if blockStart+row < len(lines) {
					rowContent.WriteString(lines[blockStart+row])
				}
			}
			sb.WriteString(strings.TrimRight(rowContent.String(), " "))
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}
