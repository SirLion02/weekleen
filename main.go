package main

import (
	"fmt"
	"log"
	"net/http"
	"weekleen/internal/handlers"
)

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/login", handlers.LoginPageHandler)

	http.HandleFunc("/login-submit", handlers.LoginSubmitHandler)

	http.HandleFunc("/session", handlers.SessionHandler)

	http.HandleFunc("/dashboard", handlers.DashboardHandler)

	http.HandleFunc("/session/step-2", handlers.SessionHandler2)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	port := ":3000"
	fmt.Printf("Server running at http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
