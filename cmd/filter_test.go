package cmd

import (
	"testing"
)

func TestFilterValidCharacters(t *testing.T) {
	input := "Hello World!"
	expectedText := "Hello World!"
	expectedIndexes := 0

	cleanText, indexes := Filter(input)

	if cleanText != expectedText {
		t.Errorf("Expected '%s', got '%s'", expectedText, cleanText)
	}

	if len(indexes) != expectedIndexes {
		t.Errorf("Expected %d indexes, got %d", expectedIndexes, len(indexes))
	}
}

func TestFilterInvalidCharacters(t *testing.T) {
	input := "Hello\x01World\x02"
	expectedText := "HelloWorld"
	expectedIndexes := 2

	cleanText, indexes := Filter(input)

	if cleanText != expectedText {
		t.Errorf("Expected '%s', got '%s'", expectedText, cleanText)
	}

	if len(indexes) != expectedIndexes {
		t.Errorf("Expected %d indexes, got %d", expectedIndexes, len(indexes))
	}
}

func TestFilterEmptyString(t *testing.T) {
	input := ""
	expectedText := ""
	expectedIndexes := 0

	cleanText, indexes := Filter(input)

	if cleanText != expectedText {
		t.Errorf("Expected '%s', got '%s'", expectedText, cleanText)
	}

	if len(indexes) != expectedIndexes {
		t.Errorf("Expected %d indexes, got %d", expectedIndexes, len(indexes))
	}
}