package internal

import (
	"os"
	"testing"
)

func TestReadFileStandard(t *testing.T) {
	filePath := "../assets/standard.txt"

	// Check if file exists first
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Skip("Standard font file not found, skipping test")
	}

	lines, err := ReadFile(filePath)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(lines) == 0 {
		t.Error("Expected non-empty lines from standard font file")
	}

	// Standard font should have 854 lines
	expectedLines := 854
	if len(lines) != expectedLines {
		t.Errorf("Expected %d lines, got %d", expectedLines, len(lines))
	}
}

func TestReadFileShadow(t *testing.T) {
	filePath := "../assets/shadow.txt"

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Skip("Shadow font file not found, skipping test")
	}

	lines, err := ReadFile(filePath)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(lines) == 0 {
		t.Error("Expected non-empty lines from shadow font file")
	}

	expectedLines := 854
	if len(lines) != expectedLines {
		t.Errorf("Expected %d lines, got %d", expectedLines, len(lines))
	}
}

func TestReadFileThinkertoy(t *testing.T) {
	filePath := "../assets/thinkertoy.txt"

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Skip("Thinkertoy font file not found, skipping test")
	}

	lines, err := ReadFile(filePath)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(lines) == 0 {
		t.Error("Expected non-empty lines from thinkertoy font file")
	}

	expectedLines := 854
	if len(lines) != expectedLines {
		t.Errorf("Expected %d lines, got %d", expectedLines, len(lines))
	}
}

func TestReadFileNonExistent(t *testing.T) {
	_, err := ReadFile("non-existent-file.txt")

	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}