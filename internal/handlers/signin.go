package handlers

import (
	"forum/internal/api/bdd"
	"forum/internal/utils"
	"github.com/google/uuid"
	"net/http"
)

// SigninHandler handles user sign-in
func SigninHandler(w http.ResponseWriter, r *http.Request) {
	// Ensure the method is POST
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is supported.", http.StatusMethodNotAllowed)
		return
	}

	// Retrieve email and password from the form
	email := r.PostFormValue("email")
	password := r.PostFormValue("password")

	// Check if email and password are provided
	if email == "" || password == "" {
		http.Error(w, "Only email are required.", http.StatusBadRequest)
		return
	}

	// Attempt to connect the account
	ok := bdd.ConnectAccount(email, password)
	if !ok {
		http.Error(w, "The user does not exist or the login information is incorrect.", http.StatusUnauthorized)
		return
	}

	// Retrieve user information
	userInfos, err := bdd.GetInfosUser(email)
	if err != nil {
		http.Error(w, "Failed to retrieve user information.", http.StatusInternalServerError)
		return
	}

	store := utils.GetStore()
	session, err := store.Get(r, "cookie-name")
	if err != nil {
		http.Error(w, "Failed to recover session.", http.StatusInternalServerError)
		return
	}

	// Set session values for authenticated user
	session.Values["authenticated"] = true
	session.Values["userId"] = userInfos.Id
	session.Values["userUUID"] = uuid.NewString()
	session.Values["username"] = userInfos.Name
	session.Values["email"] = userInfos.Email
	session.Values["profilePicture"] = userInfos.ImagePp
	session.Values["authority"] = userInfos.Authority

	// Save the session
	err = session.Save(r, w)
	if err != nil {
		http.Error(w, "Failed to save session.", http.StatusInternalServerError)
		return
	}
	// Redirect to home page after successful sign-in
	http.Redirect(w, r, "/", http.StatusFound)
}
