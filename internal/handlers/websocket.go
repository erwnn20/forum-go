package handlers

import (
	"fmt"
	"forum/internal/utils/post"
	"net/http"
	"strings"
)

// HandleWS handles WebSocket requests based on the URL path
func HandleWS(w http.ResponseWriter, r *http.Request) {
	// Switch statement to determine WebSocket handling based on URL path
	switch strings.TrimPrefix(r.URL.Path, "/echo") {
	case "/topic":
		// Handle WebSocket requests for topics
		post.HandleTopicWS(w, r)
		break
	case "/commentary":
		// Handle WebSocket requests for commentaries
		post.HandleCommentaryWS(w, r)
		break
	default:
		// Return a 404 Not Found error if the URL path doesn't match any WebSocket endpoint
		http.Redirect(w, r, fmt.Sprintf("/error?code=404&message=%s", "Endpoint not found"), http.StatusSeeOther)
	}
}
