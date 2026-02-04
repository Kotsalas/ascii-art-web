package internal

import (
	"testing"
)

func TestGenerateResultStandard(t *testing.T) {
	text := "A"
	banner := "standard"

	result, warning, err := GenerateResult(text, banner)

	if err != nil {
		t.Skipf("Assets not available for testing: %v", err)
	}

	if result == "" {
		t.Error("Expected non-empty result for standard banner")
	}

	if warning != "" {
		t.Error("Expected no warning for valid input")
	}
}

func TestGenerateResultShadow(t *testing.T) {
	text := "A"
	banner := "shadow"

	result, _, err := GenerateResult(text, banner)

	if err != nil {
		t.Skipf("Assets not available for testing: %v", err)
	}

	if result == "" {
		t.Error("Expected non-empty result for shadow banner")
	}
}

func TestGenerateResultThinkertoy(t *testing.T) {
	text := "A"
	banner := "thinkertoy"

	result, _, err := GenerateResult(text, banner)

	if err != nil {
		t.Skipf("Assets not available for testing: %v", err)
	}

	if result == "" {
		t.Error("Expected non-empty result for thinkertoy banner")
	}
}

func TestGenerateResultEmptyText(t *testing.T) {
	text := ""
	banner := "standard"

	result, _, err := GenerateResult(text, banner)

	if err != nil {
		t.Skipf("Assets not available for testing: %v", err)
	}

	// Should handle empty text gracefully
	if result != "\n" {
		t.Errorf("Expected single newline for empty text, got '%s'", result)
	}
}

func TestGenerateResultWithNewlines(t *testing.T) {
	text := "A\\nB"
	banner := "standard"

	result, _, err := GenerateResult(text, banner)

	if err != nil {
		t.Skipf("Assets not available for testing: %v", err)
	}

	if result == "" {
		t.Error("Expected non-empty result for text with newlines")
	}

	// Should contain multiple lines
	if len(result) < 10 { // Reasonable minimum for multi-line output
		t.Error("Expected longer result for multi-line input")
	}
}

func TestGenerateResultSpecialCharacters(t *testing.T) {
	text := "Hello!"
	banner := "standard"

	result, _, err := GenerateResult(text, banner)

	if err != nil {
		t.Skipf("Assets not available for testing: %v", err)
	}

	if result == "" {
		t.Error("Expected non-empty result for text with special characters")
	}
}

func TestGenerateResultInvalidBanner(t *testing.T) {
	text := "Hello"
	banner := "nonexistent"

	_, _, err := GenerateResult(text, banner)

	if err == nil {
		t.Error("Expected error for invalid banner file")
	}
}

func TestGenerateResultFilteredCharsWarning(t *testing.T) {
	text := "Hello\x00World"
	banner := "standard"

	_, warning, err := GenerateResult(text, banner)

	if err != nil {
		t.Skipf("Assets not available for testing: %v", err)
	}

	if warning == "" {
		t.Error("Expected warning for filtered characters")
	}
}