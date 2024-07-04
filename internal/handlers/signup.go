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

	if bdd.TestUserForCreate(bdd.BddId, username, email) {
		newUser := bdd.User{
			Name:              username,
			Email:             email,
			PassWord:          bdd.HidePassWord(password),
			DateCreateAccount: time.Now(),
			ImagePp:           "null",
			ConnexionDate:     time.Now(),
		}

		bdd.InsertUser(bdd.BddId, newUser)
		store := utils.GetStore()
		session, _ := store.Get(r, "cookie-name")
		session.Values["authenticated"] = true
		session.Values["username"] = username
		session.Values["userId"] = uuid.NewString()
		err := session.Save(r, w)
		if err != nil {
			return
		}
		http.Redirect(w, r, "/", http.StatusFound)
	} else {
		fmt.Fprintln(w, "User already exists.")
	}
}
