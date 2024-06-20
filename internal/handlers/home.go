package handlers

import "net/http"

// HomePageHandler Handles the route to the home page
func HomePageHandler(w http.ResponseWriter, r *http.Request) {
	
	if r.URL.Path != "/" {
		http.Error(w, "not found.", http.StatusNotFound)
		return
	}

	http.ServeFile(w, r, "web/templates/homepage.html")
}
