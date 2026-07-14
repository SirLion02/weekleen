package handlers

import (
	"net/http"
	"html/template"
)

func SessionHandler (w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("template/base.html", "template/session1.html")
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	tmpl.ExecuteTemplate(w, "base.html", nil)

}
