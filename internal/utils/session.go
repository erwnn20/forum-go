package utils

import (
	"github.com/gorilla/sessions"
	"log"
	"net/http"
	"os"
)

// Variable that stores sessions
var store *sessions.CookieStore

// InitializeSessionStore initializes the CookieStore with a unique secret key
func InitializeSessionStore() {
	secretKey := os.Getenv("SESSION_KEY")
	if secretKey == "" {
		log.Fatal("No secret key found")
	}
	store = sessions.NewCookieStore([]byte(secretKey))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   3600 * 24 * 7, // Set cookie expiration time to 1 week
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

// GetStore returns the CookieStore instance
func GetStore() *sessions.CookieStore {
	return store
}

func GetSessionAuthenticated(r *http.Request) bool {
	session, _ := store.Get(r, "cookie-name")
	authenticated, ok := session.Values["authenticated"].(bool)
	return ok && authenticated
}

func GetSessionUserId(r *http.Request) int {
	session, _ := store.Get(r, "cookie-name")
	userId, ok := session.Values["user_id"].(int)
	if !ok {
		return 0
	}
	return userId
}

func GetSessionUserUUID(r *http.Request) string {
	session, _ := store.Get(r, "cookie-name")
	userUUID, ok := session.Values["user_id"].(string)
	if !ok {
		return ""
	}
	return userUUID
}

func GetSessionUsername(r *http.Request) string {
	session, _ := store.Get(r, "cookie-name")
	username, ok := session.Values["username"].(string)
	if !ok {
		return ""
	}
	return username
}

func GetSessionEmail(r *http.Request) string {
	session, _ := store.Get(r, "cookie-name")
	email, ok := session.Values["email"].(string)
	if !ok {
		return ""
	}
	return email
}

func GetSessionProfilePicture(r *http.Request) string {
	session, _ := store.Get(r, "cookie-name")
	profilePicture, ok := session.Values["profilePicture"].(string)
	if !ok {
		return ""
	}
	return profilePicture
}

func GetSessionAuthority(r *http.Request) int {
	session, _ := store.Get(r, "cookie-name")
	authority, ok := session.Values["authority"].(int)
	if !ok {
		return 0
	}
	return authority
}
