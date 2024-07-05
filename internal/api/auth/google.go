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

func (a *App) OAuthHandler(w http.ResponseWriter, r *http.Request) {
	url := a.GoogleConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (a *App) OAuthCallbackHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")

	tok, err := a.GoogleConfig.Exchange(context.Background(), code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	client := a.GoogleConfig.Client(context.Background(), tok)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer resp.Body.Close()

	var userInfo map[string]interface{}

	err = json.NewDecoder(resp.Body).Decode(&userInfo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	primaryEmail := userInfo["email"].(string)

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

	userInfos, _ := bdd.GetInfosUser(userInfo["email"].(string))
	store := utils.GetStore()
	session, _ := store.Get(r, "cookie-name")
	session.Values["authenticated"] = true
	session.Values["userId"] = userInfos.Id
	session.Values["userUUID"] = uuid.NewString()
	session.Values["username"] = userInfos.Name
	session.Values["email"] = userInfos.Email
	session.Values["profilePicture"] = userInfos.ImagePp
	session.Values["authority"] = userInfos.Authority
	errSave := session.Save(r, w)
	if errSave != nil {
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}
