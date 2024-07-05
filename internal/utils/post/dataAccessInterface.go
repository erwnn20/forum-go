package post

type DataAccess interface {
	GetUser(id int) User
	ListIdUser() []int
	GetTopic(id int) Topic
	ListIdTopic() []int
	GetPost(id int) Post
	ListIdPost() []int
	GetCommentary(id int) Commentary
	ListIdCommentary() []int
	InsertPost(post Post) int
	InsertTopic(topic Topic) int
	InsertCommentary(commentary Commentary) int
}
