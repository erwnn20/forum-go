package post

// temp
import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"net/http"
	"time"
)

var topicList []*Topic
var _ = NewTopic("title")

type Topic struct {
	ID    int
	Title string
}

func NewTopic(title string) *Topic {
	var newTopic = &Topic{Title: title}
	newTopic.ID = len(topicList)
	topicList = append(topicList, newTopic)
	return newTopic
}

func getTopicById(ID int) *Topic {
	for _, topic := range topicList {
		if topic.ID == ID {
			return topic
		}
	}
	return nil
}

func (topic *Topic) newPost(values *WsTopicMessage) {
	NewPost(values.Title, values.TextContent, values.ImgData, time.Now(), topic.ID, values.UserID)
}

func (topic *Topic) GetPosts() (output []FrontPost) {
	for _, post := range postList {
		if post.TopicID == topic.ID {
			output = append(output, post.toFront())
		}
	}
	return
}

type WsTopicMessage struct {
	TopicID     int    `json:"topicID"`
	UserID      int    `json:"userID"`
	Title       string `json:"title"`
	TextContent string `json:"textContent"`
	ImgData     string `json:"imgData"`
}

func HandleTopicWS(w http.ResponseWriter, r *http.Request) {
	var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	conn, _ := upgrader.Upgrade(w, r, nil)

	var msgOutput = new(WsTopicMessage)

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

		if msgOutput.Title != "" {
			msgOutput.UserID = NewUser(fmt.Sprintf("user%d", len(userList))).ID // supp
			getTopicById(msgOutput.TopicID).newPost(msgOutput)
		}

		// send postList from topic back to browser
		data, _ := json.Marshal(getTopicById(msgOutput.TopicID).GetPosts())
		if err := conn.WriteMessage(msgType, data); err != nil {
			fmt.Printf("err socket : %s", err)
			return
		}
	}
}
