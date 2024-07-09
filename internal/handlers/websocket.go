package handlers

import (
	"fmt"
	"forum/internal/api/bdd"
	"forum/internal/utils/post"
	"net/http"
	"strings"
)

// HandleWS handles WebSocket requests based on the URL path
func HandleWS(w http.ResponseWriter, r *http.Request) {
	da := bdd.DataAccess{}

	// Switch statement to determine WebSocket handling based on URL path
	switch strings.TrimPrefix(r.URL.Path, "/echo") {
	case "/user":
		post.HandleUserWS(w, r, da)
		break
	case "/topic":
		// Handle WebSocket requests for topics
		post.HandleTopicWS(w, r, da)
		break
	case "/post":
		// Handle WebSocket requests for posts
		post.HandlePostWS(w, r, da)
		break
	case "/commentary":
		// Handle WebSocket requests for commentaries
		post.HandleCommentaryWS(w, r, da)
		break
	case "/reaction":
		// Handle WebSocket requests for reactions
		post.HandleReactionWS(w, r, da)
		break
	default:
		// Return a 404 Not Found error if the URL path doesn't match any WebSocket endpoint
		http.Redirect(w, r, fmt.Sprintf("/error?code=404&message=%s", "Endpoint not found"), http.StatusSeeOther)
	}
	/*var upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow connections from any origin
		},
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Failed to upgrade to WebSocket:", err)
		return
	}
	defer conn.Close()

	for {
		// Read message from browser
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("Error reading message:", err)
			return
		}

		// Print the message to the console
		fmt.Printf("Received: %s\n", msg)

		// Write message back to browser
		if err = conn.WriteMessage(msgType, msg); err != nil {
			fmt.Println("Error writing message:", err)
			return
		}
	}*/
}
