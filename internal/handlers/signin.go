package handlers

import (
	"fmt"
	"forum/internal/api/bdd"
	"forum/internal/utils"
	"github.com/google/uuid"
	"net/http"
	"time"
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
		Name:              "melvin",
		Email:             email,
		Password:          password,
		DateCreateAccount: time.Now(),
		ImagePp:           "null",
		Authority:         1,
		ConnexionDate:     time.Now(),
	}

	var ok, _ = bdd.ConnectAccount(bdd.DB, newUser)
	if ok {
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
		fmt.Fprintf(w, "The user does not exist")
	}
}
