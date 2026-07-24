package handlers

import (
	"html/template"
	"net/http"
	"weekleen/internal/auth"
	"weekleen/internal/db"
)

// Handlers aggregates the dependencies required by the HTTP handlers.
//
//   - tmpl – a pre‑parsed set of all HTML templates used by the app.
//   - repo – an implementation of the data‑access Repository interface.
//   - authSvc – currently we use the functions from the auth package directly;
//     wrapping them in an interface would be the next step for full testability.
//
// By exposing the handlers as methods (h *Handlers) we can easily inject a
// mock repository in tests or swap the real Postgres implementation later.
type Handlers struct {
	tmpl *template.Template
	repo db.Repository
	// auth utilities are stateless, so we keep using the auth package functions.
}

// NewHandlers creates a Handlers instance with the given dependencies.
func NewHandlers(tmpl *template.Template, repo db.Repository) *Handlers {
	return &Handlers{tmpl: tmpl, repo: repo}
}

// LoginPageHandler renders the login page (base + login).
func (h *Handlers) LoginPageHandler(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.ExecuteTemplate(w, "login.html", nil); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// LoginSubmitHandler validates credentials; it still uses the auth helpers.
func (h *Handlers) LoginSubmitHandler(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username_or_email")
	password := r.FormValue("password")

	if username == "" || password == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`<p class="text-red-500 text-xs mt-1">Username dan password wajib diisi</p>`))
		return
	}

	dummyHash, _ := auth.HashPassword("password123")
	if username == "layen_" && auth.CheckPassword(password, dummyHash) {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`<p class="text-red-500 text-xs mt-1">Username/password salah</p>`))
}

// DashboardHandler fetches data through the repository and renders the dashboard.
func (h *Handlers) DashboardHandler(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetDashboardData()
	if err != nil {
		http.Error(w, "data error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "dashboard.html", data); err != nil {
		http.Error(w, "render error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// SessionHandler renders the first step of the session flow (session1).
func (h *Handlers) SessionHandler(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.ExecuteTemplate(w, "session1.html", nil); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// SessionHandler2 renders the second step (session2).
func (h *Handlers) SessionHandler2(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.ExecuteTemplate(w, "session2.html", nil); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
