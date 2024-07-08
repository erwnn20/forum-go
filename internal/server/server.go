package server

import (
	"crypto/tls"
	"errors"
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

// StartServer initializes the server, loads environment variables, sets up OAuth configurations,
// initializes the session store and database, defines route handlers, and starts the HTTPS server.
func StartServer() {
	// Load environment variables from the .env file
	errenv := godotenv.Load()
	if errenv != nil {
		log.Fatal("Error loading .env file")
	}

	// Retrieve Google OAuth credentials from environment variables
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SEC")
	if clientID == "" || clientSecret == "" {
		log.Fatal("Google OAuth credentials are not configured correctly.")
	}

	// Retrieve GitHub OAuth credentials from environment variables
	githubClientID := os.Getenv("GITHUB_CLIENT_ID")
	githubClientSecret := os.Getenv("GITHUB_CLIENT_SEC")
	if githubClientID == "" || githubClientSecret == "" {
		log.Fatal("GitHub OAuth credentials are not configured correctly.")
	}

	// Configure Google OAuth2 settings
	googleConf := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  "https://localhost/auth/callback",
		Scopes:       []string{"email", "profile"},
		Endpoint:     google.Endpoint,
	}

	// Configure GitHub OAuth2 settings
	githubConf := &oauth2.Config{
		ClientID:     githubClientID,
		ClientSecret: githubClientSecret,
		RedirectURL:  "https://localhost/auth/github/callback",
		Scopes:       []string{"user:email"},
		Endpoint:     github.Endpoint,
	}

	// Initialize the auth.App structure with the OAuth configurations
	app := auth.App{
		GoogleConfig: googleConf,
		GithubConfig: githubConf,
	}

	// Initialize the session store
	utils.InitializeSessionStore()
	// Initialize the database
	bdd.InitBdd()

	// Create a new HTTP request multiplexer
	mux := http.NewServeMux()

	// Serve static files from the "web/static" directory
	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Serve internal files from the "internal" directory (if necessary)
	internalFs := http.FileServer(http.Dir("internal"))
	mux.Handle("/internal/", http.StripPrefix("/internal/", internalFs))

	// Define route handlers for various endpoints
	mux.HandleFunc("/", handlers.HomePageHandler)
	mux.HandleFunc("/signup", handlers.SignupHandler)
	mux.HandleFunc("/signin", handlers.SigninHandler)
	mux.HandleFunc("/logout", handlers.LogoutHandler)
	mux.HandleFunc("/error", handlers.ErrorHandler)

	// OAuth authentication handlers for Google
	mux.HandleFunc("/auth/oauth", app.OAuthHandler)
	mux.HandleFunc("/auth/callback", app.OAuthCallbackHandler)

	// OAuth authentication handlers for GitHub
	mux.HandleFunc("/auth/github/login", app.GithubLoginHandler)
	mux.HandleFunc("/auth/github/callback", app.GithubCallbackHandler)

	// WebSocket handler for echo functionality
	mux.HandleFunc("/echo/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/echo/") {
			handlers.HandleWS(w, r)
		} else {
			http.NotFound(w, r)
		}
	})

	// Test handler for serving a static HTML file
	mux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/topic.html")
	})

	// Apply rate limiting to the mux
	rateLimitedMux := utils.RateLimiter(mux)

	// Configure the HTTPS server with TLS settings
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

	// Start the HTTPS server in a separate goroutine
	go func() {
		log.Println("Server started on https://localhost")
		err := server.ListenAndServeTLS("server.crt", "server.key")
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Error starting HTTPS server: %v", err)
		}
	}()

	// Keep the main goroutine running indefinitely
	select {}
}
