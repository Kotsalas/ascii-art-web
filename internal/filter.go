package internal

// FilteredChar holds info about a filtered character
type FilteredChar struct {
	Char     rune
	Position int
}

func Filter(Text string) (string, []FilteredChar) {
	cleanText := ""
	var filtered []FilteredChar

	runeIndex := 1 // 1-based for user-friendly position reporting in warnings
	for _, ch := range Text {
		if ch < 32 || ch > 126 { // Printable ASCII: space (32) through tilde (126)
			filtered = append(filtered, FilteredChar{Char: ch, Position: runeIndex})
		} else {
			cleanText += string(ch)
		}
		runeIndex++
	}

	return cleanText, filtered
}
