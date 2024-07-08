package handlers

import (
	"fmt"
	"net/http"
)

// HomePageHandler handles the route to the home page
func HomePageHandler(w http.ResponseWriter, r *http.Request) {
	// Check if the URL path is exactly "/"
	if r.URL.Path != "/" {
		http.Redirect(w, r, fmt.Sprintf("/error?code=404&message=%s", "Page not found"), http.StatusSeeOther)
		return
	}

	// Serve the home page HTML file
	http.ServeFile(w, r, "web/templates/homepage.html")
}
