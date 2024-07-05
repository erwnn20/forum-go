package post

import "time"

type Topic struct {
	Id      int
	Title   string
	TopicId int
}

func (topic *Topic) newPost(da DataAccess, values *WsPostMessage) {
	NewPost(da, values.Title, values.TextContent, values.ImgData, time.Now(), topic.Id, values.UserID)
}

func (topic *Topic) GetPosts(da DataAccess) (output []FrontPost) {
	for _, postId := range da.ListIdPost() {
		postLocal := da.GetPost(postId)
		if postLocal.TopicId == topic.Id {
			output = append(output, postLocal.toFront(da))
		}
	}
	return
}

func NewTopic(title string, da DataAccess) *Topic {
	var newTopic = &Topic{Id: len(da.ListIdTopic()), Title: title, TopicId: len(da.ListIdTopic())}
	da.InsertTopic(*newTopic)
	return newTopic
}

func getTopicById(ID int, da DataAccess) *Topic {
	for _, topicId := range da.ListIdTopic() {
		topic := da.GetTopic(topicId)
		if topic.Id == ID {
			return &topic
		}
	}
	return nil
}
