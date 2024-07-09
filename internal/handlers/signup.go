package handlers

import (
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
	password := r.PostFormValue("confirmPassword")

	// Check if username, email, and password are provided
	if username == "" || email == "" || password == "" {
		utils.SendNotification(w, utils.Notification{
			Status:      "error",
			Message:     "Please enter an email, a username and a valid password",
			Color:       "red",
			Title:       "Error",
			DisplayTime: 5000,
		})
		return
	}

	// Check if the user can be created
	if !bdd.TestUserForCreate(username, email) {
		utils.SendNotification(w, utils.Notification{
			Status:      "error",
			Message:     "User already exists.",
			Color:       "red",
			Title:       "Error",
			DisplayTime: 5000,
		})
		return
	}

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
	utils.SendNotification(w, utils.Notification{
		Status:      "ok",
		Message:     "Account created successfully",
		Color:       "green",
		Title:       "Connected",
		DisplayTime: 5000,
	})
}
