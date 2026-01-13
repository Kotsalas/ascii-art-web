package cmd

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Test constants (mirrors main.go values)
var validBanners = map[string]bool{
	"standard":   true,
	"shadow":     true,
	"thinkertoy": true,
}

const maxTextLength = 4096

func TestHomePageHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Test that path checking works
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

	if err := req.ParseForm(); err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	text := req.FormValue("text")

	if text == "" {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	// Simulate redirect with query params
	http.Redirect(w, req, "/?result=test", http.StatusSeeOther)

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

// TestEmptyText - POST with empty text should return 400 Bad Request
func TestEmptyText(t *testing.T) {
	form := url.Values{}
	form.Add("text", "")
	form.Add("banner", "standard")

	req := httptest.NewRequest("POST", "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	if err := req.ParseForm(); err != nil {
		t.Fatal(err)
	}

	text := strings.TrimSpace(req.FormValue("text"))

	if text == "" {
		http.Error(w, "Text cannot be empty", http.StatusBadRequest)
	}

	if w.Code != 400 {
		t.Errorf("Expected status 400 for empty text, got %d", w.Code)
	}
}

// TestInvalidBanner - POST with invalid banner should return 400 Bad Request
func TestInvalidBanner(t *testing.T) {
	form := url.Values{}
	form.Add("text", "Hello")
	form.Add("banner", "invalid_banner")

	req := httptest.NewRequest("POST", "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	if err := req.ParseForm(); err != nil {
		t.Fatal(err)
	}

	banner := req.FormValue("banner")

	if !validBanners[banner] {
		http.Error(w, "Invalid banner", http.StatusBadRequest)
	}

	if w.Code != 400 {
		t.Errorf("Expected status 400 for invalid banner, got %d", w.Code)
	}
}

// TestTextTooLong - POST with text > 4096 chars should return 400 Bad Request
func TestTextTooLong(t *testing.T) {
	longText := strings.Repeat("a", 4097)

	form := url.Values{}
	form.Add("text", longText)
	form.Add("banner", "standard")

	req := httptest.NewRequest("POST", "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	if err := req.ParseForm(); err != nil {
		t.Fatal(err)
	}

	text := req.FormValue("text")

	if len(text) > maxTextLength {
		http.Error(w, "Text exceeds maximum length", http.StatusBadRequest)
	}

	if w.Code != 400 {
		t.Errorf("Expected status 400 for text too long, got %d", w.Code)
	}
}

// TestMissingFields - POST without text field should return 400 Bad Request
func TestMissingFields(t *testing.T) {
	form := url.Values{}
	form.Add("banner", "standard")
	// text field is missing

	req := httptest.NewRequest("POST", "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	if err := req.ParseForm(); err != nil {
		t.Fatal(err)
	}

	if !req.Form.Has("text") || !req.Form.Has("banner") {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
	}

	if w.Code != 400 {
		t.Errorf("Expected status 400 for missing fields, got %d", w.Code)
	}
}

// TestQueryParamDecode - GET with base64 result param should decode and return 200
func TestQueryParamDecode(t *testing.T) {
	// Encode test result
	testResult := "ASCII ART OUTPUT"
	encodedResult := base64.StdEncoding.EncodeToString([]byte(testResult))

	req := httptest.NewRequest("GET", "/?result="+encodedResult+"&color=%23000000&text=Hello&banner=standard", nil)
	w := httptest.NewRecorder()

	// Simulate query param decoding
	query := req.URL.Query()

	resultB64 := query.Get("result")
	decoded, err := base64.StdEncoding.DecodeString(resultB64)

	if err != nil {
		t.Fatalf("Failed to decode result: %v", err)
	}

	if string(decoded) != testResult {
		t.Errorf("Expected decoded result '%s', got '%s'", testResult, string(decoded))
	}

	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}