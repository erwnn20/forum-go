package server

import (
	"fmt"
	"forum/internal/handlers"
	"forum/internal/utils"
	"net/http"
	"strings"
)

func StartServer() {
	utils.InitializeSessionStore()

	fs := http.FileServer(http.Dir("web/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	internalFs := http.FileServer(http.Dir("internal"))
	http.Handle("/internal/", http.StripPrefix("/internal/", internalFs))

	http.HandleFunc("/", handlers.HomePageHandler)
	http.HandleFunc("/signup", handlers.SignupHandler)
	http.HandleFunc("/signin", handlers.SigninHandler)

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
