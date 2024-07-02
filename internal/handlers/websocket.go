package handlers

import (
	"forum/internal/utils/post"
	"net/http"
	"strings"
)

func HandleWS(w http.ResponseWriter, r *http.Request) {
	switch strings.TrimPrefix(r.URL.Path, "/echo") {
	case "/topic":
		post.HandleTopicWS(w, r)
		break
	case "/commentary":
		post.HandleCommentaryWS(w, r)
		break
	default:
		http.NotFound(w, r)
	}
}
