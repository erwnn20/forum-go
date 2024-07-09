package auth

import "golang.org/x/oauth2"

// App holds the OAuth2 configurations for Google and GitHub.
type App struct {
	GoogleConfig *oauth2.Config
	GithubConfig *oauth2.Config
}
