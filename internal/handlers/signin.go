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
		utils.SendNotification(w, utils.Notification{
			Status:      "error",
			Message:     "Please enter an email and a valid password.",
			Color:       "red",
			Title:       "Error",
			DisplayTime: 5000,
		})
		return
	}

	// Attempt to connect the account
	ok := bdd.ConnectAccount(email, password)
	if !ok {
		utils.SendNotification(w, utils.Notification{
			Status:      "error",
			Message:     "The user does not exist or the login information is incorrect.",
			Color:       "red",
			Title:       "Error",
			DisplayTime: 5000,
		})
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
	utils.SendNotification(w, utils.Notification{
		Status:      "ok",
		Message:     "Connected to your account",
		Color:       "green",
		Title:       "Connected",
		DisplayTime: 5000,
	})
}
