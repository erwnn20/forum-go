package handlers

import (
	"fmt"
	"forum/internal/utils"
	"net/http"
)

// LogoutHandler handles user logout by destroying the session
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieve the session store
	store := utils.GetStore()
	session, _ := store.Get(r, "cookie-name")

	// Set the session to expire immediately
	session.Options.MaxAge = -1
	err := session.Save(r, w)
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf("/error?code=500&message=%s", "Failed to destroy session"), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}
