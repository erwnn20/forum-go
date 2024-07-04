package auth

import "golang.org/x/oauth2"

type App struct {
	GoogleConfig *oauth2.Config
	GithubConfig *oauth2.Config
}
