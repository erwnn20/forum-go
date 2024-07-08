package handlers

import "net/http"

// HomePageHandler handles the route to the home page
func HomePageHandler(w http.ResponseWriter, r *http.Request) {
	// Check if the URL path is exactly "/"
	if r.URL.Path != "/" {
		http.Error(w, "not found.", http.StatusNotFound)
		return
	}

	// Serve the home page HTML file
	http.ServeFile(w, r, "web/templates/homepage.html")
}
