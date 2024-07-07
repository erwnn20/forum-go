package handlers

import (
	"html/template"
	"net/http"
)

func ErrorHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	message := r.URL.Query().Get("message")

	tmpl, err := template.ParseFiles("web/templates/error.html")
	if err != nil {
		http.Error(w, "Could not parse template", http.StatusInternalServerError)
		return
	}

	data := struct {
		ErrorCode    string
		ErrorMessage string
	}{
		ErrorCode:    code,
		ErrorMessage: message,
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		return
	}
}
