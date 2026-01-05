package main

import (
	"html/template"
	"log"
	"net/http"
)

type PageData struct {
	Result string
}

func main() {
	// Parse templates
	tmpl, err := template.ParseFiles("templates/template.html")
	if err != nil {
		log.Fatal("Error loading template:", err)
	}

	// GET /
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		tmpl.Execute(w, nil)
	})

	// POST /ascii-art
	http.HandleFunc("/ascii-art", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		text := r.FormValue("text")
		banner := r.FormValue("banner")

		if text == "" || banner == "" {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		// Generate ASCII art (replace this with your ascii-art function)
		result := GenerateAsciiArt(text, banner)

		data := PageData{Result: result}
		tmpl.Execute(w, data)
	})

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Dummy ASCII art generator function
func GenerateAsciiArt(text, banner string) string {
	return "ASCII art for " + text + " with banner " + banner
}
