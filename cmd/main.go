package main

import (
	"fmt"
	"net/http"
)

// Handles the route to the home page
func homePageHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "not found.", http.StatusNotFound)
		return
	}

	http.ServeFile(w, r, "web/templates/homepage.html")
}

func main() {
	http.HandleFunc("/", homePageHandler)

	fmt.Println("Server started on port 8080\nhttp://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		return
	}
}
