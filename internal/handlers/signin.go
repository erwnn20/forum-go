package handlers

import (
	"forum/internal/api"
	"forum/internal/api/bdd"
	"forum/internal/utils"
	"github.com/google/uuid"
	"net/http"
)

func SigninHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is supported.", http.StatusMethodNotAllowed)
		return
	}

	email := r.PostFormValue("email")
	password := r.PostFormValue("password")

	if email == "" || password == "" {
		http.Error(w, "Only email are required.", http.StatusBadRequest)
		return
	}
	newUser := bdd.User{
		Email:    email,
		Password: password,
	}

	var ok, _ = bdd.ConnectAccount(newUser)
	if ok {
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
			Message:     "Invalid email or password",
			Color:       "red",
			Title:       "Error",
			DisplayTime: 5000,
		})
	}
}
