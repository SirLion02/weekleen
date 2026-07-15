package handlers

import (
	"html/template"
	"net/http"
)

var templates = template.Must(template.ParseGlob("template/*.html"))

func SessionHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "base.html", nil)
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func SessionHandler2(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "session2.html", nil)
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
