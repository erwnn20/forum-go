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

func (a *App) GithubLoginHandler(w http.ResponseWriter, r *http.Request) {
	url := a.GithubConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (a *App) GithubCallbackHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")

	tok, err := a.GithubConfig.Exchange(context.Background(), code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	client := a.GithubConfig.Client(context.Background(), tok)

	resp, err := client.Get("https://api.github.com/user")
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

	emailResp, err := client.Get("https://api.github.com/user/emails")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer emailResp.Body.Close()

	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}

	err = json.NewDecoder(emailResp.Body).Decode(&emails)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var primaryEmail string
	for _, email := range emails {
		if email.Primary {
			primaryEmail = email.Email
			break
		}
	}

	if primaryEmail == "" {
		http.Error(w, "No primary email found", http.StatusInternalServerError)
		return
	}

	userInfo["email"] = primaryEmail

	randomUsername := bdd.GenerateNameUser()
	if bdd.TestUserForCreate(randomUsername, userInfo["email"].(string)) {
		newUser := bdd.User{
			Name:              randomUsername,
			Email:             primaryEmail,
			DateCreateAccount: time.Now(),
			ImagePp:           userInfo["avatar_url"].(string),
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
