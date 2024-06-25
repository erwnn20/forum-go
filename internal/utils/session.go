package utils

import (
	"github.com/gorilla/sessions"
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
