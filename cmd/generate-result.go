package cmd

func GenerateResult(text string, inputFile string) string {
	Text := text
	InputFile := "./assets/" + inputFile + ".txt"

	// Filter unsupported characters
	cleanText, indexes := Filter(Text)

	// Read ASCII art style file
	lines := ReadFile(InputFile)

	// Generate and print ASCII art
	output := GenerateArt(cleanText, lines)

	// Print indexes of unsupported characters
	PrintNPErr(indexes)

	return output
}
