package utils

import (
	"github.com/gorilla/sessions"
	"net/http"
)

// Variable that stores sessions
var store *sessions.CookieStore

// InitializeSessionStore initializes the CookieStore with a unique secret key
func InitializeSessionStore() {
	store = sessions.NewCookieStore([]byte("qzdlnkq,klv5dvdb12fgeiràtç_'(g,bn;,:,5;5;5e2fsrggfqs2f"))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   3600 * 24 * 7, // Set cookie expiration time to 1 week
		HttpOnly: true,
	}
}

// GetStore returns the CookieStore instance
func GetStore() *sessions.CookieStore {
	return store
}

func GetSessionAuthenticated(r *http.Request) bool {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["authenticated"].(bool)
}

func GetSessionUserId(r *http.Request) int {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["userId"].(int)
}

func GetSessionUserUUID(r *http.Request) string {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["userUUID"].(string)
}

func GetSessionUsername(r *http.Request) string {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["username"].(string)
}

func GetSessionEmail(r *http.Request) string {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["email"].(string)
}

func GetSessionProfilePicture(r *http.Request) string {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["profilePicture"].(string)
}

func GetSessionAuthority(r *http.Request) int {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["authority"].(int)
}
