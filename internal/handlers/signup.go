package handlers

import (
	"net/http"
)

func SignupHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is supported.", http.StatusMethodNotAllowed)
		return
	}

	username := r.PostFormValue("username")
	email := r.PostFormValue("email")
	password := r.PostFormValue("password")

	if username == "" || email == "" || password == "" {
		http.Error(w, "Only username and email are required.", http.StatusBadRequest)
		return
	}

}
