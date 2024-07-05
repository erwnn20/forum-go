package post

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"net/http"
	"os"
	"time"
)

var commentaryList []*Commentary

type Commentary struct {
	ID             int
	TextContent    string
	ImgContent     string
	DateCommentary time.Time

	UserID int
	PostID int
}

func NewCommentary(textContent string, imgBase64 string, dateCommentary time.Time, userID int, postID int) *Commentary {
	var ID = len(commentaryList)
	var newCommentary = &Commentary{ID: ID, TextContent: textContent, ImgContent: imgSaveCommentary(ID, imgBase64), DateCommentary: dateCommentary, UserID: userID, PostID: postID}
	commentaryList = append(commentaryList, newCommentary)
	return newCommentary
}

func imgSaveCommentary(commentaryID int, imgData64 string) (imgPath string) {
	imgPath = ""
	if imgData64 != "" {
		imgPath = fmt.Sprintf("img_commentary%d.png", commentaryID)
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

func getCommentaryById(ID int) *Commentary {
	for _, comment := range commentaryList {
		if comment.ID == ID {
			return comment
		}
	}
	return nil
}

func (comment *Commentary) toFront() (output FrontCommentary) {
	output.TextContent = comment.TextContent
	output.ImgContent = comment.ImgContent
	output.Date = comment.DateCommentary
	output.User = *getUserById(comment.UserID)
	return
}

type FrontCommentary struct {
	TextContent string
	ImgContent  string
	Date        time.Time
	User        User
}

type WsCommentaryMessage struct {
	PostID      int    `json:"postID"`
	UserID      int    `json:"userID"`
	TextContent string `json:"textContent"`
	ImgData     string `json:"imgData"`
}

func HandleCommentaryWS(w http.ResponseWriter, r *http.Request) {
	var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	conn, _ := upgrader.Upgrade(w, r, nil)

	var msgOutput = new(WsCommentaryMessage)

	for {
		_, msg, errMsg := conn.ReadMessage()
		if errMsg != nil {
			return
		}

		err := json.Unmarshal(msg, msgOutput)
		if err != nil {
			fmt.Println(err)
		}

		if msgOutput.TextContent != "" || msgOutput.ImgData != "" {
			msgOutput.UserID = NewUser(fmt.Sprintf("user%d", len(userList))).ID // supp
			NewCommentary(msgOutput.TextContent, msgOutput.ImgData, time.Now(), msgOutput.UserID, msgOutput.PostID)
		}
	}
}
