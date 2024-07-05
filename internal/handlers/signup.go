package handlers

import (
	"fmt"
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

	if bdd.TestUserForCreate(bdd.DB, username, email) {
		newUser := bdd.User{
			Name:              username,
			Email:             email,
			Password:          password,
			DateCreateAccount: time.Now(),
			ImagePp:           utils.GetRandomProfilePicture(),
			ConnexionDate:     time.Now(),
		}

		bdd.InsertUser(bdd.DB, newUser)
		userInfos, _ := bdd.GetInfosUser(bdd.DB, email)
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
		http.Redirect(w, r, "/", http.StatusFound)
	} else {
		fmt.Fprintln(w, "User already exists.")
	}
}
