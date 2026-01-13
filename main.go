package main

import (
	"ascii-art-web/internal"
	"encoding/base64"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type PageData struct {
	Result  string
	Color   string
	Text    string
	Banner  string
	Error   string
	Warning string
}

var validBanners = map[string]bool{
	"standard":   true,
	"shadow":     true,
	"thinkertoy": true,
}

const maxTextLength = 4096

func main() {
	// Parse templates
	tmpl, err := template.ParseFiles("templates/template.html")
	if err != nil {
		log.Fatal("Error loading template:", err)
	}

	// Helper to render template with error
	renderError := func(w http.ResponseWriter, status int, data PageData) {
		w.WriteHeader(status)
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		}
	}

	fileServer := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// GET /
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.Error(w, "404 Not Found", http.StatusNotFound)
			return
		}

		// Decode query parameters
		query := r.URL.Query()
		data := PageData{
			Color:  query.Get("color"),
			Text:   query.Get("text"),
			Banner: query.Get("banner"),
		}

		// Decode base64-encoded result
		if resultB64 := query.Get("result"); resultB64 != "" {
			if decoded, err := base64.StdEncoding.DecodeString(resultB64); err == nil {
				data.Result = string(decoded)
			}
		}

		// Decode base64-encoded warning
		if warningB64 := query.Get("warning"); warningB64 != "" {
			if decoded, err := base64.StdEncoding.DecodeString(warningB64); err == nil {
				data.Warning = string(decoded)
			}
		}

		err := tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
			return
		}
	})

	// POST /ascii-art
	http.HandleFunc("/ascii-art", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Parse form data
		if err := r.ParseForm(); err != nil {
			http.Error(w, "400 Bad Request", http.StatusBadRequest)
			return
		}

		text := r.FormValue("text")
		banner := r.FormValue("banner")
		color := r.FormValue("color")

		// Prepare data for error responses (preserve user input)
		data := PageData{
			Text:   text,
			Banner: banner,
			Color:  color,
		}

		// Validation: Check for missing fields
		if !r.Form.Has("text") || !r.Form.Has("banner") {
			data.Error = "Missing required fields"
			renderError(w, http.StatusBadRequest, data)
			return
		}

		// Validation: Empty or whitespace-only text
		if strings.TrimSpace(text) == "" {
			data.Error = "Text cannot be empty"
			renderError(w, http.StatusBadRequest, data)
			return
		}

		// Validation: Text too long
		if len(text) > maxTextLength {
			data.Error = "Text exceeds maximum length (4096 characters)"
			renderError(w, http.StatusBadRequest, data)
			return
		}

		// Validation: Invalid banner
		if !validBanners[banner] {
			data.Error = "Invalid banner: must be standard, shadow, or thinkertoy"
			renderError(w, http.StatusBadRequest, data)
			return
		}

		// Check if banner file exists before generating
		bannerFile := "./assets/" + banner + ".txt"
		if _, err := os.Stat(bannerFile); os.IsNotExist(err) {
			data.Error = "Banner file not found"
			renderError(w, http.StatusNotFound, data)
			return
		}

		// Generate the art
		result, warning, err := internal.GenerateResult(text, banner)
		if err != nil {
			data.Error = "Failed to generate ASCII art: " + err.Error()
			renderError(w, http.StatusInternalServerError, data)
			return
		}

		// Build redirect URL with query parameters
		params := url.Values{}
		params.Set("result", base64.StdEncoding.EncodeToString([]byte(result)))
		params.Set("color", color)
		params.Set("text", text)
		params.Set("banner", banner)
		if warning != "" {
			params.Set("warning", base64.StdEncoding.EncodeToString([]byte(warning)))
		}

		// Redirect back to home with query params
		http.Redirect(w, r, "/?"+params.Encode(), http.StatusSeeOther)
	})

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
