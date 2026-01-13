package internal

import (
	"strings"
	"testing"
)

func TestGenerateArtBasic(t *testing.T) {
	// Mock ASCII art lines (simplified for testing)
	mockLines := make([]string, 9*95) // 95 printable ASCII chars, 9 lines each
	for i := range mockLines {
		mockLines[i] = "*" // Simple mock pattern
	}

	text := "A"
	result := GenerateArt(text, mockLines)

	if result == "" {
		t.Error("Expected non-empty result for valid input")
	}

	// Should have 8 lines (charHeight-1)
	lines := strings.Split(strings.TrimRight(result, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("Expected 8 lines, got %d", len(lines))
	}
}

func TestGenerateArtEmptyString(t *testing.T) {
	mockLines := make([]string, 9*95)
	for i := range mockLines {
		mockLines[i] = "*"
	}

	text := ""
	result := GenerateArt(text, mockLines)

	if result != "\n" {
		t.Errorf("Expected single newline for empty string, got '%s'", result)
	}
}

func TestGenerateArtWithNewline(t *testing.T) {
	mockLines := make([]string, 9*95)
	for i := range mockLines {
		mockLines[i] = "*"
	}

	text := "A\\nB"
	result := GenerateArt(text, mockLines)

	if result == "" {
		t.Error("Expected non-empty result for input with newline")
	}

	// Should contain multiple sections separated by newlines
	if !strings.Contains(result, "\n") {
		t.Error("Expected result to contain newlines")
	}
}

func TestGenerateArtInvalidCharacters(t *testing.T) {
	mockLines := make([]string, 9*95)
	for i := range mockLines {
		mockLines[i] = "*"
	}

	text := "A\x01B" // Contains invalid character
	result := GenerateArt(text, mockLines)

	// Should still generate output for valid characters
	if result == "" {
		t.Error("Expected non-empty result even with invalid characters")
	}
}

func TestGenerateArtMultipleCharacters(t *testing.T) {
	mockLines := make([]string, 9*95)
	for i := range mockLines {
		mockLines[i] = "*"
	}

	text := "ABC"
	result := GenerateArt(text, mockLines)

	if result == "" {
		t.Error("Expected non-empty result for multiple characters")
	}

	// Each line should be longer for multiple characters
	lines := strings.Split(strings.TrimRight(result, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("Expected 8 lines, got %d", len(lines))
	}

	// Each line should contain multiple asterisks
	for _, line := range lines {
		if len(line) < 3 { // At least 3 characters worth
			t.Errorf("Expected longer lines for multiple characters, got '%s'", line)
		}
	}
}