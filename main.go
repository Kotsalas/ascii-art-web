package main

import (
	"ascii-art-web/cmd"
	"html/template"
	"log"
	"net/http"
)

type PageData struct {
	Result string
	Color  string
	Text   string
	Banner string
}

var tempResult string
var tempColor string
var tempText string
var tempBanner string

func main() {
	// Parse templates
	tmpl, err := template.ParseFiles("templates/template.html")
	if err != nil {
		log.Fatal("Error loading template:", err)
	}

	fileServer := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// GET /
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.Error(w, "404 Not Found", http.StatusNotFound)
			return
		}
		// We pass the global result to the template
		data := PageData{
			Result: tempResult,
			Color:  tempColor,
			Text:   tempText,
			Banner: tempBanner,
		}
		if tempColor != "" {
			data.Color = tempColor
		}
		err := tmpl.Execute(w, data)
		if err != nil {
   			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
   			return
}

		// Clear it after showing so it doesn't stay there forever
		tempResult = ""
	})

	// POST /ascii-art
	http.HandleFunc("/ascii-art", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		text := r.FormValue("text")
		banner := r.FormValue("banner")
		color := r.FormValue("color")

		// 1. Generate the art
		tempResult = GenerateAsciiArt(text, banner)
		tempColor = color
		tempText = text
		tempBanner = banner

		// 2. REDIRECT back to home (GET /)
		// This changes the browser URL back to localhost:8080/
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Dummy ASCII art generator function
func GenerateAsciiArt(text, banner string) string {
	return cmd.GenerateResult(text, banner)
}
