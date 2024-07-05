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

func GetSessionAuthenticated(r *http.Request) interface{} {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["authenticated"]
}

func GetSessionUserId(r *http.Request) interface{} {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["userId"]
}

func GetSessionUserUUID(r *http.Request) interface{} {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["userUUID"]
}

func GetSessionUsername(r *http.Request) interface{} {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["username"]
}

func GetSessionEmail(r *http.Request) interface{} {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["email"]
}

func GetSessionProfilePicture(r *http.Request) interface{} {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["profilePicture"]
}

func GetSessionAuthority(r *http.Request) interface{} {
	session, _ := store.Get(r, "cookie-name")
	return session.Values["authority"]
}
