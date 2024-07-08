package handlers

import (
	"fmt"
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
	var ok = bdd.ConnectAccount(email, password)
	if ok {
		// Retrieve user information
		userInfos, _ := bdd.GetInfosUser(email)
		store := utils.GetStore()
		session, _ := store.Get(r, "cookie-name")

		// Set session values for authenticated user
		session.Values["authenticated"] = true
		session.Values["userId"] = userInfos.Id
		session.Values["userUUID"] = uuid.NewString()
		session.Values["username"] = userInfos.Name
		session.Values["email"] = userInfos.Email
		session.Values["profilePicture"] = userInfos.ImagePp
		session.Values["authority"] = userInfos.Authority

		// Save the session
		err := session.Save(r, w)
		if err != nil {
			return
		}
		// Redirect to home page after successful sign-in
		http.Redirect(w, r, "/", http.StatusFound)
	} else {
		fmt.Fprintf(w, "The user does not exist")
	}
}
