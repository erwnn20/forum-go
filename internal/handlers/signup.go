package handlers

import (
	"forum/internal/api"
	"forum/internal/api/bdd"
	"forum/internal/utils"
	"github.com/google/uuid"
	"net/http"
	"time"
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

	if bdd.TestUserForCreate(username, email) {
		newUser := bdd.User{
			Name:              username,
			Email:             email,
			Password:          password,
			DateCreateAccount: time.Now(),
			ImagePp:           utils.GetRandomProfilePicture(),
			ConnexionDate:     time.Now(),
		}

		bdd.InsertUser(newUser)
		userInfos, _ := bdd.GetInfosUser(email)
		store := utils.GetStore()
		session, _ := store.Get(r, "cookie-name")
		session.Values["authenticated"] = true
		session.Values["userId"] = userInfos.Id
		session.Values["userUUID"] = uuid.NewString()
		session.Values["username"] = userInfos.Name
		session.Values["email"] = userInfos.Email
		session.Values["profilePicture"] = userInfos.ImagePp
		session.Values["authority"] = userInfos.Authority
		err := session.Save(r, w)
		if err != nil {
			return
		}
		//http.Redirect(w, r, "/", http.StatusFound)
		api.SendNotification(w, api.Notification{
			Status:      "ok",
			Message:     "Connected to your account",
			Color:       "green",
			Title:       "Connected",
			DisplayTime: 5000,
		})
	} else {
		api.SendNotification(w, api.Notification{
			Status:      "error",
			Message:     "User already exists",
			Color:       "red",
			Title:       "Error",
			DisplayTime: 5000,
		})
	}
}
