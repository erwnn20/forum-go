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

type Commentary struct {
	Id                int
	DateCommentary    time.Time
	ImgContent        string
	CommentaryContent string
	IdUser            int
	IdPost            int
}

func (comment *Commentary) toFront(da DataAccess) (output FrontCommentary) {
	output.TextContent = comment.CommentaryContent
	output.ImgContent = comment.ImgContent
	output.Date = comment.DateCommentary
	output.User = da.GetUser(comment.IdUser)
	return
}

type FrontCommentary struct {
	TextContent string
	ImgContent  string
	Date        time.Time
	User        User
}

func NewCommentary(da DataAccess, textContent string, imgBase64 string, dateCommentary time.Time, userID int, postID int) *Commentary {
	var ID = len(da.ListIdCommentary())
	var newCommentary = &Commentary{Id: ID, CommentaryContent: textContent, ImgContent: imgSaveCommentary(ID, imgBase64), DateCommentary: dateCommentary, IdUser: userID, IdPost: postID}
	da.InsertCommentary(*newCommentary)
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

// WS

type WsCommentaryMessage struct {
	Index       int    `json:"index"`
	PostID      int    `json:"postID"`
	UserID      int    `json:"userID"`
	TextContent string `json:"textContent"`
	ImgData     string `json:"imgData"`
}

func HandleCommentaryWS(w http.ResponseWriter, r *http.Request, da DataAccess) {
	var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	conn, _ := upgrader.Upgrade(w, r, nil)

	var data []byte
	var msgOutput = new(WsCommentaryMessage)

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

		if msgOutput.UserID != -1 && (msgOutput.TextContent != "" || msgOutput.ImgData != "") {
			NewCommentary(da, msgOutput.TextContent, msgOutput.ImgData, time.Now(), msgOutput.UserID, msgOutput.PostID)
		}

		data, _ = json.Marshal(map[string]any{"index": msgOutput.Index, "postComments": da.GetPost(msgOutput.PostID).getComments(da)})
		if err := conn.WriteMessage(msgType, data); err != nil {
			fmt.Printf("err socket : %s", err)
			return
		}
	}
}
