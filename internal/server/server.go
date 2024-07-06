package server

import (
	"fmt"
	"forum/internal/api/auth"
	"forum/internal/api/bdd"
	"forum/internal/handlers"
	"forum/internal/utils"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
	"log"
	"net/http"
	"os"
	"strings"
)

func StartServer() {
	errenv := godotenv.Load()
	if errenv != nil {
		log.Fatal("Error loading .env file")
	}

	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SEC")

	githubClientID := os.Getenv("GITHUB_CLIENT_ID")
	githubClientSecret := os.Getenv("GITHUB_CLIENT_SEC")

	googleConf := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  "http://localhost:8000/auth/callback",
		Scopes:       []string{"email", "profile"},
		Endpoint:     google.Endpoint,
	}

	githubConf := &oauth2.Config{
		ClientID:     githubClientID,
		ClientSecret: githubClientSecret,
		RedirectURL:  "http://localhost:8000/auth/github/callback",
		Scopes:       []string{"user:email"},
		Endpoint:     github.Endpoint,
	}

	app := auth.App{
		GoogleConfig: googleConf,
		GithubConfig: githubConf,
	}

	utils.InitializeSessionStore()
	bdd.InitBdd()

	fs := http.FileServer(http.Dir("web/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	internalFs := http.FileServer(http.Dir("internal"))
	http.Handle("/internal/", http.StripPrefix("/internal/", internalFs))

	http.HandleFunc("/", handlers.HomePageHandler)
	http.HandleFunc("/signup", handlers.SignupHandler)
	http.HandleFunc("/signin", handlers.SigninHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	http.HandleFunc("/auth/oauth", app.OAuthHandler)
	http.HandleFunc("/auth/callback", app.OAuthCallbackHandler)

	http.HandleFunc("/auth/github/login", app.GithubLoginHandler)
	http.HandleFunc("/auth/github/callback", app.GithubCallbackHandler)

	http.HandleFunc("/echo/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/echo/") {
			handlers.HandleWS(w, r)
		} else {
			http.NotFound(w, r)
		}
	})

	// for test
	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/topic.html")
	})

	fmt.Println("Server started on port 8080 \nhttp://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		return
	}
}
