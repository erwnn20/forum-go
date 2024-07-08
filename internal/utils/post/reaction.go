package post

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/utils"
	"github.com/gorilla/websocket"
	"net/http"
)

var valueToLike = map[string]int{
	"like":    1,
	"dislike": -1,
}

type Reaction struct {
	Id              int
	LikeOrDislike   int
	ReactionContent string

	IdPost int
	IdUser int
}

func (reaction Reaction) toFront(da DataAccess) (output FrontReaction) {
	output.ID = reaction.Id
	output.Like = reaction.LikeOrDislike
	output.ReactionContent = reaction.ReactionContent
	output.User = da.GetUser(reaction.IdUser)
	return
}

type FrontReaction struct {
	ID              int
	Like            int
	ReactionContent string
	User            User
}

func NewReaction(da DataAccess, likeOrDislike int, reactionContent string, idPost int, idUser int) *Reaction {
	var ID = len(da.ListIdReaction())
	var newReaction = &Reaction{Id: ID, LikeOrDislike: likeOrDislike, ReactionContent: reactionContent, IdPost: idPost, IdUser: idUser}
	da.InsertReaction(*newReaction)
	return newReaction
}

func SetReaction(postID int, userID int, valueLike string, da DataAccess) {
	likeValue := valueToLike[valueLike]

	if reactionID, err := da.GetReaction(postID, userID); reactionID != -1 {
		reaction := da.GetReactionByID(reactionID)
		reaction.LikeOrDislike = likeValue
		err := da.UpdateReaction(reaction)
		if err != nil {
			_ = fmt.Errorf("error : %v", err)
		}
	} else if errors.Is(err, sql.ErrNoRows) {
		NewReaction(da, likeValue, "", postID, userID)
	} else {
		_ = fmt.Errorf("error : %v", err)
	}
}

func GetTopicReaction(da DataAccess, topicID int, userID int) (output map[int]FrontReaction) {
	output = make(map[int]FrontReaction)
	for _, post := range da.GetTopic(topicID).GetPosts(da) {
		reactionID, _ := da.GetReaction(post.ID, userID)
		if reactionID != -1 {
			reaction := da.GetReactionByID(reactionID)
			output[reaction.IdPost] = reaction.toFront(da)
		}
	}
	return
}

// WS

type WsReactionMessage struct {
	Method  string `json:"method"`
	Index   int    `json:"index"`
	TopicID int    `json:"topicID"`
	PostID  int    `json:"postID"`
	UserID  int    `json:"userID"`
	Value   string `json:"value"`
}

func HandleReactionWS(w http.ResponseWriter, r *http.Request, da DataAccess) {
	var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	conn, _ := upgrader.Upgrade(w, r, nil)

	var data []byte
	var msgOutput = new(WsReactionMessage)

	for {
		msgType, msg, errMsg := conn.ReadMessage()
		if errMsg != nil {
			return
		}

		err := json.Unmarshal(msg, msgOutput)
		if err != nil {
			fmt.Println(err)
		}

		msgOutput.UserID = -1
		session, _ := utils.GetStore().Get(r, "cookie-name")
		if session.Values["userId"] != nil {
			msgOutput.UserID = session.Values["userId"].(int)
		}

		if msgOutput.UserID != -1 {
			if msgOutput.Method == "post" {
				SetReaction(msgOutput.PostID, msgOutput.UserID, msgOutput.Value, da)
				data, _ = json.Marshal(map[string]any{"index": msgOutput.Index, "postLike": da.GetPost(msgOutput.PostID).getLikeRatio(da)})
			} else if msgOutput.Method == "get" {
				data, _ = json.Marshal(map[string]any{"list": GetTopicReaction(da, msgOutput.TopicID, msgOutput.UserID)})
			}
		} else {
			data, _ = json.Marshal(map[string]any{"err": "user"})
		}

		if err := conn.WriteMessage(msgType, data); err != nil {
			fmt.Printf("err socket : %s", err)
			return
		}
	}
}
