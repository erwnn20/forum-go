package bdd

import (
	"database/sql"
	"errors"
	"log"
)

type DataAccess struct{}

// GetUser with param pointer of dataBaseUser and id and return a Struct User
func (da DataAccess) GetUser(id int) User {
	println(id)
	query := `SELECT id, name, email, dateCreateAccount, imagePp, authority   FROM users WHERE id = ?`
	row := DB.QueryRow(query, id)

	var user User
	err := row.Scan(&user.Id, &user.Name, &user.Email, &user.DateCreateAccount, &user.ImagePp, &user.Authority)
	if err != nil {
		log.Fatal("GetUser : ", err)
	}
	return user
}

// ListIdUser returns a slice of user IDs
func (da DataAccess) ListIdUser() []int {
	query := `SELECT id FROM users`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal("ListIdUser (1) : ", err)
	}

	var userId []int

	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal("ListIdUser (2) : ", err)
		}
		userId = append(userId, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("ListIdUser (3) : ", err)
	}

	return userId
}

// GetTopic take int id and return a Struct Topic
func (da DataAccess) GetTopic(id int) Topic {
	query := `SELECT id, title, topicId FROM topics WHERE id = ?`
	row := DB.QueryRow(query, id)

	var topic Topic
	err := row.Scan(&topic.Id, &topic.Title, &topic.TopicId)
	if err != nil {
		return Topic{Id: -1}
	}
	return topic
}

// ListIdTopic returns a slice of topic IDs
func (da DataAccess) ListIdTopic() []int {
	query := `SELECT id FROM topics`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal("ListIdTopic (1) : ", err)
	}

	var topicsId []int

	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal("ListIdTopic (2) : ", err)
		}
		topicsId = append(topicsId, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("ListIdTopic (3) : ", err)
	}

	return topicsId
}

// InsertTopic with param pointer of dataBaseUser and struct Topic
func (da DataAccess) InsertTopic(topic Topic) int {
	query := `INSERT INTO topics (id, title, topicId) 
				VALUES (?, ?, ?) RETURNING id`
	var pk int
	err := DB.QueryRow(query, topic.Id, topic.Title, topic.TopicId).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("InsertTopic (1) : No rows found with ID :", pk)
		}
		log.Fatal("InsertTopic (2) : ", err)
	}
	return pk
}

// GetPost take int id and return a Struct Post
func (da DataAccess) GetPost(id int) Post {
	query := `SELECT id, title, textContent, imgContent, datePost, idUser, topicId  FROM posts WHERE id = ?`
	row := DB.QueryRow(query, id)

	var post Post
	err := row.Scan(&post.Id, &post.Title, &post.TextContent, &post.ImgContent, &post.DatePost, &post.IdUser, &post.TopicId)
	if err != nil {
		log.Fatal("GetPost : ", err)
	}
	return post
}

// ListIdPost returns a slice of post IDs
func (da DataAccess) ListIdPost() []int {
	query := `SELECT id FROM posts`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal("ListIdPost (1) : ", err)
	}

	var postId []int

	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal("ListIdPost (2) : ", err)
		}
		postId = append(postId, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("ListIdPost (3) : ", err)
	}

	return postId
}

// InsertPost with param pointer of dataBaseUser and struct Post and return the id of the Post
func (da DataAccess) InsertPost(post Post) int {
	query := `INSERT INTO posts (id, title, textContent, imgContent, datePost, idUser, topicId) 
				VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := DB.QueryRow(query, post.Id, post.Title, post.TextContent, post.ImgContent, post.DatePost, post.IdUser, post.TopicId).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("InsertPost (1) : No rows found with ID ", pk)
		}
		log.Fatal("InsertPost (2) : ", err)
	}
	return pk
}

// GetCommentary take int id and return a Struct Commentary
func (da DataAccess) GetCommentary(id int) Commentary {
	query := `SELECT id, dateCommentary, imgContent, CommentaryContent, idUser, idPost FROM commentaries WHERE id = ?`
	row := DB.QueryRow(query, id)

	var commentary Commentary
	err := row.Scan(&commentary.Id, &commentary.DateCommentary, &commentary.ImgContent, &commentary.CommentaryContent, &commentary.IdUser, &commentary.IdPost)
	if err != nil {
		log.Fatal("GetCommentary : ", err)
	}
	return commentary
}

// ListIdCommentary returns a slice of Commentary IDs
func (da DataAccess) ListIdCommentary() []int {
	query := `SELECT id FROM commentaries`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal("ListIdCommentary (1) : ", err)
	}

	var commentariesId []int

	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal("ListIdCommentary (2) : ", err)
		}
		commentariesId = append(commentariesId, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("ListIdCommentary (3) : ", err)
	}

	return commentariesId
}

// InsertCommentary with param pointer of dataBaseUser and struct Commentary and return the id of the Commentary
func (da DataAccess) InsertCommentary(commentary Commentary) int {
	query := `INSERT INTO commentaries (id, dateCommentary, imgContent, CommentaryContent, idUser, IdPost) 
				VALUES (?, ?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := DB.QueryRow(query, commentary.Id, commentary.DateCommentary, commentary.ImgContent, commentary.CommentaryContent, commentary.IdUser, commentary.IdPost).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("InsertCommentary (1) : No rows found with ID ", pk)
		}
		log.Fatal("InsertCommentary (2) : ", err)
	}
	return pk
}

// GetReactionByID take int id and return a Struct Reaction
func (da DataAccess) GetReactionByID(id int) Reaction {
	query := `SELECT id, likeOrDislike, reactionContent, idPost, idUser FROM reactions WHERE id = ?`
	row := DB.QueryRow(query, id)

	var reaction Reaction
	err := row.Scan(&reaction.Id, &reaction.LikeOrDislike, &reaction.ReactionContent, &reaction.IdPost, &reaction.IdUser)
	if err != nil {
		log.Fatal("GetReactionByID : ", err)
	}
	return reaction
}

// GetReaction takes int idPost and int idUser and returns an int reaction id
func (da DataAccess) GetReaction(idPost int, idUser int) (int, error) {
	query := `SELECT id FROM reactions WHERE idPost = ? AND idUser = ?`
	row := DB.QueryRow(query, idPost, idUser)

	var id int
	err := row.Scan(&id)
	if err != nil {
		return -1, err
	}
	return id, nil
}

// ListIdReaction returns a slice of Reaction IDs
func (da DataAccess) ListIdReaction() []int {
	query := `SELECT id FROM reactions`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal("ListIdReaction (1) : ", err)
	}
	var reactionsId []int
	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal("ListIdReaction (2) : ", err)
		}
		reactionsId = append(reactionsId, id)
	}
	if err := rows.Err(); err != nil {
		log.Fatal("ListIdReaction (3) : ", err)
	}
	return reactionsId
}

// InsertReaction with param pointer of dataBaseUser and struct Reaction and return the id of the Reaction
func (da DataAccess) InsertReaction(reaction Reaction) int {
	query := `INSERT INTO reactions (id, likeOrDislike, reactionContent, idPost, IdUser) 
				VALUES (?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := DB.QueryRow(query, reaction.Id, reaction.LikeOrDislike, reaction.ReactionContent, reaction.IdPost, reaction.IdUser).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("InsertReaction (1) : No rows found with ID ", pk)
		}
		log.Fatal("InsertReaction (2) : ", err)
	}
	return pk
}

// UpdateReaction take a Reaction and update Reaction in the database based on its ID
func (da DataAccess) UpdateReaction(reaction Reaction) error {
	query := `UPDATE reactions SET likeOrDislike = ?, reactionContent = ? WHERE id = ?`
	_, err := DB.Exec(query, reaction.LikeOrDislike, reaction.ReactionContent, reaction.Id)
	if err != nil {
		return err
	}
	return nil
}
