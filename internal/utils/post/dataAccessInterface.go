package post

type DataAccess interface {
	GetUser(id int) User
	ListIdUser() []int

	GetTopic(id int) Topic
	ListIdTopic() []int
	InsertTopic(topic Topic) int

	GetPost(id int) Post
	ListIdPost() []int
	InsertPost(post Post) int

	GetCommentary(id int) Commentary
	ListIdCommentary() []int
	InsertCommentary(commentary Commentary) int

	GetReactionByID(id int) Reaction
	GetReaction(idPost int, idUser int) (int, error)
	ListIdReaction() []int
	InsertReaction(reaction Reaction) int
	UpdateReaction(reaction Reaction) error
}
