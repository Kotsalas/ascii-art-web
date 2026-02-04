package internal

import (
	"testing"
)

func TestFilterValidCharacters(t *testing.T) {
	input := "Hello World!"
	expectedText := "Hello World!"
	expectedFiltered := 0

	cleanText, filtered := Filter(input)

	if cleanText != expectedText {
		t.Errorf("Expected '%s', got '%s'", expectedText, cleanText)
	}

	if len(filtered) != expectedFiltered {
		t.Errorf("Expected %d filtered chars, got %d", expectedFiltered, len(filtered))
	}
}

func TestFilterInvalidCharacters(t *testing.T) {
	input := "Hello\x01World\x02"
	expectedText := "HelloWorld"
	expectedFiltered := 2

	cleanText, filtered := Filter(input)

	if cleanText != expectedText {
		t.Errorf("Expected '%s', got '%s'", expectedText, cleanText)
	}

	if len(filtered) != expectedFiltered {
		t.Errorf("Expected %d filtered chars, got %d", expectedFiltered, len(filtered))
	}

	// Check that positions are correct
	if filtered[0].Position != 6 {
		t.Errorf("Expected first filtered char at position 6, got %d", filtered[0].Position)
	}
	if filtered[1].Position != 12 {
		t.Errorf("Expected second filtered char at position 12, got %d", filtered[1].Position)
	}
}

func TestFilterEmptyString(t *testing.T) {
	input := ""
	expectedText := ""
	expectedFiltered := 0

	cleanText, filtered := Filter(input)

	if cleanText != expectedText {
		t.Errorf("Expected '%s', got '%s'", expectedText, cleanText)
	}

	if len(filtered) != expectedFiltered {
		t.Errorf("Expected %d filtered chars, got %d", expectedFiltered, len(filtered))
	}
}