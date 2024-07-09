package handlers

import (
	"html/template"
	"net/http"
)

// ErrorHandler handles the error page rendering based on the error code and message
func ErrorHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	message := r.URL.Query().Get("message")

	// Parse the error template
	tmpl, err := template.ParseFiles("web/templates/error.html")
	if err != nil {
		http.Error(w, "Could not parse template", http.StatusInternalServerError)
		return
	}

	// Data to be passed to the template
	data := struct {
		ErrorCode    string
		ErrorMessage string
	}{
		ErrorCode:    code,
		ErrorMessage: message,
	}

	// Execute the template with the provided data
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Unable to run template", http.StatusInternalServerError)
		return
	}
}
