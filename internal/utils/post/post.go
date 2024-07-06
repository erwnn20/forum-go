package post

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"forum/internal/utils"
	"github.com/gorilla/websocket"
	"net/http"
	"os"
	"strconv"
	"strings"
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

func (post *Post) toFront(da DataAccess) (output FrontPost) {
	output.ID = post.Id
	output.Title = post.Title
	output.TextContent = post.TextContent
	output.ImgContent = post.ImgContent
	output.Date = post.DatePost
	output.User = da.GetUser(post.IdUser)
	output.Comments = post.getComments(da)
	return
}

func (post *Post) getComments(da DataAccess) (output []FrontCommentary) {
	for _, commentId := range da.ListIdCommentary() {
		comment := da.GetCommentary(commentId)
		if comment.IdPost == post.Id {
			output = append(output, comment.toFront(da))
		}
	}
	return
}

type FrontPost struct {
	ID          int
	Title       string
	TextContent string
	ImgContent  string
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

	var msgOutput = new(WsPostMessage)

	for {
		msgType, msg, errMsg := conn.ReadMessage()
		if errMsg != nil {
			return
		}

		if string(msg) != "get" {
			err := json.Unmarshal(msg, msgOutput)
			if err != nil {
				fmt.Println(err)
			}
		}

		msgOutput.TopicID = -1
		segments := strings.Split(r.URL.Path, "/")
		if number, err := strconv.Atoi(segments[len(segments)-1]); err == nil {
			msgOutput.TopicID = number
		} else {
			_ = fmt.Errorf("failed to convert to number: %v", err)
		}

		if msgOutput.Title != "" {
			session, _ := utils.GetStore().Get(r, "cookie-name")
			msgOutput.UserID = session.Values["userId"].(int)
			da.GetTopic(msgOutput.TopicID).newPost(da, msgOutput)
		}

		// send postList from topic back to browser
		data, _ := json.Marshal(da.GetTopic(msgOutput.TopicID).GetPosts(da))
		if err := conn.WriteMessage(msgType, data); err != nil {
			fmt.Printf("err socket : %s", err)
			return
		}
	}
}
