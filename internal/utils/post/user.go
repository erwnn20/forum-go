package post

import (
	"encoding/json"
	"fmt"
	"forum/internal/utils"
	"github.com/gorilla/websocket"
	"net/http"
	"time"
)

type User struct {
	Id                int
	Name              string
	Email             string
	Password          string
	DateCreateAccount time.Time
	ImagePp           string
	Authority         int
	ConnexionDate     time.Time
}

// WS

type WsUserMessage struct {
	Method string `json:"method"`
	UserID int
}

func HandleUserWS(w http.ResponseWriter, r *http.Request, da DataAccess) {
	var upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	conn, _ := upgrader.Upgrade(w, r, nil)

	var data []byte
	var msgOutput = new(WsUserMessage)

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

		if msgOutput.Method == "get" && msgOutput.UserID != -1 {
			data, _ = json.Marshal(map[string]any{"user": da.GetUser(msgOutput.UserID)})
		} else {
			data, _ = json.Marshal(map[string]any{"err": "user"})
		}

		if err := conn.WriteMessage(msgType, data); err != nil {
			fmt.Printf("err socket : %s", err)
			return
		}
	}
}
