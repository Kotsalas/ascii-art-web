package internal

import (
	"bufio"
	"fmt"
	"os"
)

func ReadFile(inputFile string) ([]string, error) {
	file, err := os.Open(inputFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close() // Ensure file handle is released even if error occurs below

	var lines []string
	scanner := bufio.NewScanner(file) // bufio.Scanner handles line-by-line reading efficiently
	for scanner.Scan() {
		lines = append(lines, scanner.Text()) // Text() returns line content without the newline
	}

	if scanner.Err() != nil {
		return nil, fmt.Errorf("error reading file: %w", scanner.Err())
	}

	return lines, nil
}
