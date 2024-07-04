package handlers

import (
	"forum/internal/utils"
	"net/http"
)

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	store := utils.GetStore()
	session, _ := store.Get(r, "cookie-name")
	session.Options.MaxAge = -1
	err := session.Save(r, w)
	if err != nil {
		http.Error(w, "Failed to destroy session", http.StatusInternalServerError)
		return
	}
}
