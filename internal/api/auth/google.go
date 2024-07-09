package auth

import (
	"context"
	"encoding/json"
	"forum/internal/api/bdd"
	"forum/internal/utils"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"net/http"
	"time"
)

// OAuthHandler initiates the Google OAuth2 login process by redirecting
// the user to the Google authorization URL.
func (a *App) OAuthHandler(w http.ResponseWriter, r *http.Request) {
	url := a.GoogleConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// OAuthCallbackHandler handles the callback from Google after the user has
// authenticated and authorized the application. It retrieves the user information
// from Google and creates a new user in the database if necessary.
func (a *App) OAuthCallbackHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")

	// Exchange the authorization code for an access token
	tok, err := a.GoogleConfig.Exchange(context.Background(), code)
	if err != nil {
		http.Error(w, "Failed to redeem code for token", http.StatusBadRequest)
		return
	}

	client := a.GoogleConfig.Client(context.Background(), tok)

	// Retrieve user information from Google
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		http.Error(w, "Failed to retrieve user infos from Google", http.StatusBadRequest)
		return
	}
	defer resp.Body.Close()

	var userInfo map[string]interface{}

	err = json.NewDecoder(resp.Body).Decode(&userInfo)
	if err != nil {
		http.Error(w, "Failed to decode user information", http.StatusInternalServerError)
		return
	}

	primaryEmail := userInfo["email"].(string)

	// Generate a random username and create a new user if necessary
	randomUsername := bdd.GenerateNameUser()
	if bdd.TestUserForCreate(randomUsername, userInfo["email"].(string)) {
		newUser := bdd.User{
			Name:              randomUsername,
			Email:             primaryEmail,
			DateCreateAccount: time.Now(),
			ImagePp:           userInfo["picture"].(string),
			ConnexionDate:     time.Now(),
		}

		bdd.InsertUser(newUser)
	}

	// Retrieve user information from the database
	userInfos, err := bdd.GetInfosUser(userInfo["email"].(string))
	if err != nil {
		http.Error(w, "Failed to retrieve user information from database", http.StatusInternalServerError)
		return
	}

	store := utils.GetStore()
	session, err := store.Get(r, "cookie-name")
	if err != nil {
		http.Error(w, "Failed to recover session", http.StatusInternalServerError)
		return
	}
	session.Values["authenticated"] = true
	session.Values["userId"] = userInfos.Id
	session.Values["userUUID"] = uuid.NewString()
	session.Values["username"] = userInfos.Name
	session.Values["email"] = userInfos.Email
	session.Values["profilePicture"] = userInfos.ImagePp
	session.Values["authority"] = userInfos.Authority
	errSave := session.Save(r, w)
	if errSave != nil {
		http.Error(w, "Failed to save session", http.StatusInternalServerError)
		return
	}

	// Redirect the user to the home page after successful login
	http.Redirect(w, r, "/", http.StatusFound)
	utils.SendNotification(w, utils.Notification{
		Status:      "ok",
		Message:     "Connected to your account",
		Color:       "green",
		Title:       "Connected",
		DisplayTime: 5000,
	})
}
