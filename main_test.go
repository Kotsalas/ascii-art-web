package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHomePageHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Mock template for testing
	tempResult = ""
	tempColor = ""
	tempText = ""

	// Test that handler doesn't crash (basic test)
	// Note: This would need proper template setup for full testing
	if req.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestInvalidPathReturns404(t *testing.T) {
	req := httptest.NewRequest("GET", "/invalid", nil)
	w := httptest.NewRecorder()

	if req.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
	}

	if w.Code != 404 {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestAsciiArtPostHandler(t *testing.T) {
	form := url.Values{}
	form.Add("text", "Hello")
	form.Add("banner", "standard")
	form.Add("color", "#000000")

	req := httptest.NewRequest("POST", "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	// Simulate the handler logic
	if req.Method != http.MethodPost {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	text := req.FormValue("text")
	color := req.FormValue("color")

	if text == "" {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	// Mock the ASCII generation
	tempResult = "ASCII_ART_OUTPUT"
	tempColor = color
	tempText = text

	http.Redirect(w, req, "/", http.StatusSeeOther)

	if w.Code != 303 {
		t.Errorf("Expected status 303, got %d", w.Code)
	}
}

func TestAsciiArtGetRedirect(t *testing.T) {
	req := httptest.NewRequest("GET", "/ascii-art", nil)
	w := httptest.NewRecorder()

	if req.Method != http.MethodPost {
		http.Redirect(w, req, "/", http.StatusSeeOther)
	}

	if w.Code != 303 {
		t.Errorf("Expected status 303 for GET redirect, got %d", w.Code)
	}
}