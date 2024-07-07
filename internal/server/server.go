package server

import (
	"crypto/tls"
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

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	internalFs := http.FileServer(http.Dir("internal"))
	mux.Handle("/internal/", http.StripPrefix("/internal/", internalFs))

	mux.HandleFunc("/", handlers.HomePageHandler)
	mux.HandleFunc("/signup", handlers.SignupHandler)
	mux.HandleFunc("/signin", handlers.SigninHandler)
	mux.HandleFunc("/logout", handlers.LogoutHandler)
	mux.HandleFunc("/error", handlers.ErrorHandler)

	mux.HandleFunc("/auth/oauth", app.OAuthHandler)
	mux.HandleFunc("/auth/callback", app.OAuthCallbackHandler)

	mux.HandleFunc("/auth/github/login", app.GithubLoginHandler)
	mux.HandleFunc("/auth/github/callback", app.GithubCallbackHandler)

	mux.HandleFunc("/echo/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/echo/") {
			handlers.HandleWS(w, r)
		} else {
			http.NotFound(w, r)
		}
	})

	// for test
	mux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/topic.html")
	})

	rateLimitedMux := utils.RateLimiter(mux)

	server := &http.Server{
		Addr:    ":443",
		Handler: rateLimitedMux,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			CipherSuites: []uint16{
				tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
				tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
			},
			PreferServerCipherSuites: true,
		},
	}

	go func() {
		fmt.Println("Server started on https://localhost")
		err := server.ListenAndServeTLS("server.crt", "server.key")
		if err != nil {
			log.Fatal("ListenAndServeTLS", err)
		}
	}()

	select {}
}
