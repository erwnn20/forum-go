package handlers

import (
	"fmt"
	"forum/internal/api/bdd"
	"forum/internal/utils"
	"github.com/google/uuid"
	"net/http"
	"time"
)

// SignupHandler handles user sign-up
func SignupHandler(w http.ResponseWriter, r *http.Request) {
	// Ensure the method is POST
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is supported.", http.StatusMethodNotAllowed)
		return
	}

	// Retrieve username, email, and password from the form
	username := r.PostFormValue("username")
	email := r.PostFormValue("email")
	password := r.PostFormValue("password")

	// Check if username, email, and password are provided
	if username == "" || email == "" || password == "" {
		http.Error(w, "Only username and email are required.", http.StatusBadRequest)
		return
	}

	// Check if the user can be created
	if bdd.TestUserForCreate(username, email) {
		// Create a new user
		newUser := bdd.User{
			Name:              username,
			Email:             email,
			Password:          password,
			DateCreateAccount: time.Now(),
			ImagePp:           utils.GetRandomProfilePicture(),
			ConnexionDate:     time.Now(),
		}

		// Insert the new user into the database
		bdd.InsertUser(newUser)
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
		// Redirect to home page after successful sign-up
		http.Redirect(w, r, "/", http.StatusFound)
	} else {
		fmt.Fprintln(w, "User already exists.")
	}
}
