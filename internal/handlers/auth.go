package handlers

import (
	"html/template"
	"net/http"
	"weekleen/internal/auth" 
)

func LoginPageHandler(w http.ResponseWriter, r *http.Request) {
    tmpl, err := template.ParseFiles("template/base.html", "template/login.html")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    tmpl.ExecuteTemplate(w, "base.html", nil)
}

func LoginSubmitHandler(w http.ResponseWriter, r *http.Request) {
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
	} else {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`<p class="text-red-500 text-xs mt-1">Username/password salah</p>`))
	}
}

