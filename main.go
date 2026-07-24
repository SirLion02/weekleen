package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"weekleen/internal/db"
	"weekleen/internal/handlers"
)

func main() {
	// Parse all templates once
	tmpl := template.Must(template.ParseGlob("template/*.html"))

	// Use mock repository for now
	repo := &db.MockRepo{}

	// Instantiate handlers with dependencies
	h := handlers.NewHandlers(tmpl, repo)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/login", h.LoginPageHandler)
	http.HandleFunc("/login-submit", h.LoginSubmitHandler)
	http.HandleFunc("/session", h.SessionHandler)
	http.HandleFunc("/dashboard", h.DashboardHandler)
	http.HandleFunc("/session/step-2", h.SessionHandler2)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	port := ":3000"
	fmt.Printf("Server running at http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
