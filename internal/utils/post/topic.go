package post

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"net/http"
	"time"
)

type Topic struct {
	Id      int
	Title   string
	TopicId int
}

func (topic Topic) newPost(da DataAccess, values *WsPostMessage) int {
	return NewPost(da, values.Title, values.TextContent, values.ImgData, time.Now(), topic.Id, values.UserID).Id
}

func (topic Topic) GetPosts(da DataAccess) (output []FrontPost) {
	for _, postId := range da.ListIdPost() {
		postLocal := da.GetPost(postId)
		if postLocal.TopicId == topic.Id {
			output = append(output, postLocal.toFront(da))
		}
	}
	return
}

func (topic Topic) GetUserPosts(da DataAccess, userID int) (output []FrontPost) {
	for _, postId := range da.ListIdPost() {
		postLocal := da.GetPost(postId)
		if postLocal.TopicId == topic.Id && postLocal.userIn(da, userID) {
			output = append(output, postLocal.toFront(da))
		}
	}
	return
}

func (topic Topic) toFront(da DataAccess) (output FrontTopic) {
	output.ID = topic.Id
	output.Title = topic.Title

	var postList = topic.GetPosts(da)
	output.Size = len(postList)
	if len(postList) > 0 {
		output.LastPost = postList[len(postList)-1]
	}
	return
}

type FrontTopic struct {
	ID       int
	Title    string
	Size     int
	LastPost FrontPost
}

func NewTopic(title string, da DataAccess) *Topic {
	var ID = len(da.ListIdTopic())
	var newTopic = &Topic{Id: ID, Title: title, TopicId: ID}
	da.InsertTopic(*newTopic)
	return newTopic
}

func getTopicList(da DataAccess) (output []FrontTopic) {
	for _, topicId := range da.ListIdTopic() {
		output = append(output, da.GetTopic(topicId).toFront(da))
	}
	return
}

// WS

type WsTopicMessage struct {
	Method string `json:"method"`
	Title  string `json:"title"`
}

func HandleTopicWS(w http.ResponseWriter, r *http.Request, da DataAccess) {
	var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	conn, _ := upgrader.Upgrade(w, r, nil)

	var data []byte
	var msgOutput = new(WsTopicMessage)

	for {
		msgType, msg, errMsg := conn.ReadMessage()
		if errMsg != nil {
			return
		}

		err := json.Unmarshal(msg, msgOutput)
		if err != nil {
			fmt.Println(err)
		}

		if msgOutput.Method == "post" {
			topicID := NewTopic(msgOutput.Title, da).Id
			data, _ = json.Marshal(map[string]any{"topic": da.GetTopic(topicID).toFront(da)})
		} else if msgOutput.Method == "get" {
			data, _ = json.Marshal(map[string]any{"list": getTopicList(da)})
		}

		// send postList from topic back to browser
		if err := conn.WriteMessage(msgType, data); err != nil {
			fmt.Printf("err socket : %s", err)
			return
		}
	}
}
