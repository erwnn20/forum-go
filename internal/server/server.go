package server

import (
	"fmt"
	"forum/internal/handlers"
	"forum/internal/utils"
	"forum/internal/utils/post"
	"net/http"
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

	// for test
	http.HandleFunc("/echo", post.HandleTopicWS)
	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/test/index.html")
	})

	fmt.Println("Server started on port 8080 \nhttp://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		return
	}
}
