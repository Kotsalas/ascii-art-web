package cmd

func GenerateResult(text string, inputFile string, inputColor string) string {
	// Parse command-line arguments
	// Text, inputFile, inputColor, rest := GetArgs(os.Args[1:])
	Text := text
	InputFile := "./assets/" + inputFile + ".txt"
	InputColor := ""
	if inputColor == "" {
		InputColor = "default"
	} else {
		InputColor = inputColor
	}

	// Filter unsupported characters
	cleanText, indexes := Filter(Text)

	// Read ASCII art style file
	lines := ReadFile(InputFile)

	// Get ANSI color code
	colorValue := GetColorValue(InputColor)

	// Generate and print ASCII art
	output := GenerateArt(cleanText, lines)
	if colorValue != "\033[0m" {
		output = colorValue + output
	}

	// Print indexes of unsupported characters
	PrintNPErr(indexes)

	return output
}
