package post

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"forum/internal/utils"
	"github.com/gorilla/websocket"
	"net/http"
	"os"
	"time"
)

var root, _ = os.Getwd()
var imgRoot = root + "\\web\\static\\img\\"

type Post struct {
	Id          int
	Title       string
	TextContent string
	ImgContent  string
	DatePost    time.Time

	IdUser  int
	TopicId int
}

func (post Post) toFront(da DataAccess) (output FrontPost) {
	output.ID = post.Id
	output.Title = post.Title
	output.TextContent = post.TextContent
	output.ImgContent = post.ImgContent
	output.LikeRatio = post.getLikeRatio(da)
	output.Date = post.DatePost
	output.User = da.GetUser(post.IdUser)
	output.Comments = post.getComments(da)
	return
}

func (post Post) getComments(da DataAccess) (output []FrontCommentary) {
	for _, commentId := range da.ListIdCommentary() {
		comment := da.GetCommentary(commentId)
		if comment.IdPost == post.Id {
			output = append(output, comment.toFront(da))
		}
	}
	return
}

func (post Post) getReactions(da DataAccess) (output []FrontReaction) {
	for _, reactionId := range da.ListIdReaction() {
		reaction := da.GetReactionByID(reactionId)
		if reaction.IdPost == post.Id {
			output = append(output, reaction.toFront(da))
		}
	}
	return
}

func (post Post) userIn(da DataAccess, userID int) bool {
	if post.IdUser == userID {
		return true
	}

	for _, comment := range post.getComments(da) {
		if comment.User.Id == userID {
			return true
		}
	}

	for _, reaction := range post.getReactions(da) {
		if reaction.User.Id == userID {
			return true
		}
	}
	return false
}

func (post Post) getLikeRatio(da DataAccess) (output int) {
	for _, reactionId := range da.ListIdReaction() {
		reaction := da.GetReactionByID(reactionId)
		if reaction.IdPost == post.Id {
			output += reaction.LikeOrDislike
		}
	}
	return
}

type FrontPost struct {
	ID          int
	Title       string
	TextContent string
	ImgContent  string
	LikeRatio   int
	Date        time.Time
	User        User
	Comments    []FrontCommentary
}

func NewPost(da DataAccess, title string, textContent string, imgBase64 string, datePost time.Time, topicID int, userID int) *Post {
	var ID = len(da.ListIdPost())
	var newPost = &Post{Id: ID, Title: title, TextContent: textContent, ImgContent: imgSavePost(ID, imgBase64), DatePost: datePost, TopicId: topicID, IdUser: userID}
	da.InsertPost(*newPost)
	return newPost
}

func imgSavePost(postID int, imgData64 string) (imgPath string) {
	imgPath = ""
	if imgData64 != "" {
		imgPath = fmt.Sprintf("img_post%d.png", postID)
		imageData, err := base64.StdEncoding.DecodeString(imgData64)
		if err != nil {
			fmt.Println("Failed to decode image:", err)
			return "error-img.png"
		}
		err = os.WriteFile(imgRoot+imgPath, imageData, 0644)
		if err != nil {
			fmt.Println("Failed to save image:", err)
			return "error-img.png"
		}
	}
	return
}

// WS

type WsPostMessage struct {
	Method      string `json:"method"`
	TopicID     int    `json:"topicID"`
	UserID      int    `json:"userID"`
	Title       string `json:"title"`
	TextContent string `json:"textContent"`
	ImgData     string `json:"imgData"`
}

func HandlePostWS(w http.ResponseWriter, r *http.Request, da DataAccess) {
	var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	conn, _ := upgrader.Upgrade(w, r, nil)

	var data []byte
	var msgOutput = new(WsPostMessage)

	for {
		msgType, msg, errMsg := conn.ReadMessage()
		if errMsg != nil {
			return
		}

		err := json.Unmarshal(msg, msgOutput)
		if err != nil {
			fmt.Println(err)
		}
		session, _ := utils.GetStore().Get(r, "cookie-name")
		msgOutput.UserID = session.Values["userId"].(int)

		if msgOutput.Method == "post" {
			if msgOutput.Title != "" {
				postID := da.GetTopic(msgOutput.TopicID).newPost(da, msgOutput)
				data, _ = json.Marshal(map[string]any{"post": da.GetPost(postID).toFront(da)})
			}
		} else if msgOutput.Method == "get" {
			data, _ = json.Marshal(map[string]any{"list": da.GetTopic(msgOutput.TopicID).GetPosts(da)})
		} else if msgOutput.Method == "filter" {
			data, _ = json.Marshal(map[string]any{"list": da.GetTopic(msgOutput.TopicID).GetUserPosts(da, msgOutput.UserID)})
		}

		// send postList from topic back to browser
		if err := conn.WriteMessage(msgType, data); err != nil {
			fmt.Printf("err socket : %s", err)
			return
		}
	}
}
