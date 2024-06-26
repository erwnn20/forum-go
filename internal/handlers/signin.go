package handlers

import "net/http"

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

	/*
		include in the part that validates the authentication

		store := utils.GetStore()
		session, _ := store.Get(r, "cookie-name")
		session.Values["authenticated"] = true
		session.Values["username"] = username
		session.Values["userId"] = uuid.NewString()
		err := session.Save(r, w)
		if err != nil {
			return
		}
		http.Redirect(w, r, "/", http.StatusFound)*/
}
