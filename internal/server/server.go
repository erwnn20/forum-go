package server

import (
	"fmt"
	"forum/internal/handlers"
	"net/http"
)

func StartServer() {
	http.HandleFunc("/", handlers.HomePageHandler)
	http.HandleFunc("/signup", handlers.SignupHandler)
	http.HandleFunc("/signin", handlers.SigninHandler)

	fmt.Println("Server started on port 8080\nhttp://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		return
	}
}
