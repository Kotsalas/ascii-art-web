package internal

// GenerateResult generates ASCII art from text using the specified font file.
// Returns: (asciiArt, warningMessage, error)
func GenerateResult(text string, inputFile string) (string, string, error) {
	filePath := "./assets/" + inputFile + ".txt"

	// Filter unsupported characters
	cleanText, filtered := Filter(text)

	// Read ASCII art style file
	lines, err := ReadFile(filePath)
	if err != nil {
		return "", "", err
	}

	// Generate ASCII art
	output := GenerateArt(cleanText, lines)

	// Format warning for filtered characters
	warning := FormatFilteredWarning(filtered)

	return output, warning, nil
}
