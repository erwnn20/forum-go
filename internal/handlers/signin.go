package handlers

import (
	"fmt"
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
		PassWord: bdd.HidePassWord(password),
	}

	if bdd.ConnectAccount(bdd.BddId, newUser) {
		store := utils.GetStore()
		session, _ := store.Get(r, "cookie-name")
		session.Values["authenticated"] = true
		session.Values["userId"] = uuid.NewString()
		err := session.Save(r, w)
		if err != nil {
			return
		}
		http.Redirect(w, r, "/", http.StatusFound)
	} else {
		fmt.Fprintf(w, "The user does not exist")
	}
}
