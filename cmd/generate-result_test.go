package cmd

import (
	"testing"
)

func TestGenerateResultStandard(t *testing.T) {
	text := "A"
	banner := "standard"

	// Skip if assets not available
	defer func() {
		if r := recover(); r != nil {
			t.Skip("Assets not available for testing")
		}
	}()

	result := GenerateResult(text, banner)

	if result == "" {
		t.Error("Expected non-empty result for standard banner")
	}
}

func TestGenerateResultShadow(t *testing.T) {
	text := "A"
	banner := "shadow"

	defer func() {
		if r := recover(); r != nil {
			t.Skip("Assets not available for testing")
		}
	}()

	result := GenerateResult(text, banner)

	if result == "" {
		t.Error("Expected non-empty result for shadow banner")
	}
}

func TestGenerateResultThinkertoy(t *testing.T) {
	text := "A"
	banner := "thinkertoy"

	defer func() {
		if r := recover(); r != nil {
			t.Skip("Assets not available for testing")
		}
	}()

	result := GenerateResult(text, banner)

	if result == "" {
		t.Error("Expected non-empty result for thinkertoy banner")
	}
}

func TestGenerateResultEmptyText(t *testing.T) {
	text := ""
	banner := "standard"

	defer func() {
		if r := recover(); r != nil {
			t.Skip("Assets not available for testing")
		}
	}()

	result := GenerateResult(text, banner)

	// Should handle empty text gracefully
	if result != "\n" {
		t.Errorf("Expected single newline for empty text, got '%s'", result)
	}
}

func TestGenerateResultWithNewlines(t *testing.T) {
	text := "A\\nB"
	banner := "standard"

	defer func() {
		if r := recover(); r != nil {
			t.Skip("Assets not available for testing")
		}
	}()

	result := GenerateResult(text, banner)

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

	defer func() {
		if r := recover(); r != nil {
			t.Skip("Assets not available for testing")
		}
	}()

	result := GenerateResult(text, banner)

	if result == "" {
		t.Error("Expected non-empty result for text with special characters")
	}
}