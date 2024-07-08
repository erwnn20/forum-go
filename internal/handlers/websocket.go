package handlers

import (
	"forum/internal/api/bdd"
	"forum/internal/utils/post"
	"net/http"
	"strings"
)

func HandleWS(w http.ResponseWriter, r *http.Request) {
	da := bdd.DataAccess{}

	switch strings.TrimPrefix(r.URL.Path, "/echo") {
	case "/user":
		post.HandleUserWS(w, r, da)
		break
	case "/topic":
		post.HandleTopicWS(w, r, da)
		break
	case "/post":
		post.HandlePostWS(w, r, da)
		break
	case "/commentary":
		post.HandleCommentaryWS(w, r, da)
		break
	case "/reaction":
		post.HandleReactionWS(w, r, da)
		break
	default:
		http.NotFound(w, r)
	}
}
