package bdd

import (
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
	"log"
	"path/filepath"
	"strconv"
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

type Post struct {
	Id          int
	Title       string
	TextContent string
	ImgContent  string
	DatePost    time.Time
	IdUser      int
	TopicId     int
}

type Topic struct {
	Id      int
	Title   string
	TopicId int
}

type Reaction struct {
	Id              int
	LikeOrDislike   int
	ReactionContent string
	IdPost          int
	IdUser          int
}

type Commentary struct {
	Id                int
	DateCommentary    time.Time
	ImgContent        string
	CommentaryContent string
	IdUser            int
	IdPost            int
}

var FilePath, _ = filepath.Abs("")
var DB *sql.DB

// HidePassWord crypt the passWord
func HidePassWord(password string) string {
	passWordInByte := []byte(password)

	hashedPassword, err := bcrypt.GenerateFromPassword(passWordInByte, bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}

	// Comparing the password with the hash
	err = bcrypt.CompareHashAndPassword(hashedPassword, passWordInByte)
	//fmt.Println(err) // nil means it is a match
	return string(hashedPassword)
}

// Connect the dataBase and return the pointer of the dataBase
func Connect() *sql.DB {
	connectStr := FilePath + "/internal/api/bdd/dataBase.db"

	db, err := sql.Open("sqlite3", connectStr)
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	return db
}

// DisConnect the dataBase
func DisConnect(db *sql.DB) {
	err := db.Close()
	if err != nil {
		return
	}
}

func Test() {

	DB = Connect()
	err := DeleteReactionValue(2)
	if err != nil {
		return
	}
	DisConnect(DB)

}

// CreateTable create every table
func CreateTable() {
	CreateTableUser()
	CreateTablePosts()
	CreateTableCommentaries()
	CreateTableReactions()
	CreateTableTopics()
}

// CreateTableUser create user in dataBase users Table
func CreateTableUser() {
	query := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE,
		password TEXT DEFAULT NULL,
		dateCreateAccount DATE NOT NULL,
		imagePp TEXT,
		authority INTEGER DEFAULT 1,
		connexionDate DATE
	);`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// DeleteTableUsers delete the users Table in dataBase
func DeleteTableUsers(db *sql.DB) {
	query := `DROP TABLE IF EXISTS users;`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// CreateTablePosts create user in dataBase posts Table
func CreateTablePosts() {
	query := `CREATE TABLE IF NOT EXISTS posts(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
	datePost DATE NOT NULL,
	textContent TEXT,
	imgContent TEXT,
	topicId int NOT NULL,
  	idUser INTEGER NOT NULL,
  	FOREIGN KEY (topicId) REFERENCES topics(id)
  	FOREIGN KEY (idUser) REFERENCES users(id)
	);`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// DeleteTablePosts with param pointer of dataBaseUser delete the posts Table in dataBase
func DeleteTablePosts(db *sql.DB) {
	query := `DROP TABLE IF EXISTS posts;`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// CreateTableCommentaries  create commentaries in dataBase commentaries Table
func CreateTableCommentaries() {
	query := `CREATE TABLE IF NOT EXISTS commentaries(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    dateCommentary DATE NOT NULL,
	imgContent TEXT,
	CommentaryContent TEXT,
	idUser INTEGER NOT NULL,
    idPost INTEGER NOT NULL,
    FOREIGN KEY (idUser) REFERENCES users(id),
    FOREIGN KEY (idPost) REFERENCES posts(id)
);`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// DeleteTableCommentaries with param pointer of dataBaseUser delete the commentaries Table in dataBase
func DeleteTableCommentaries(db *sql.DB) {
	query := `DROP TABLE IF EXISTS commentaries;`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// CreateTableReactions with param pointer of dataBaseUser create commentaries in dataBase reactions Table
func CreateTableReactions() {
	//likeOrDislike = 0 n reactions, dislike = -1, like = 1
	query := `CREATE TABLE IF NOT EXISTS reactions(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    likeOrDislike INTEGER DEFAULT 0,
    reactionContent TEXT,
    idPost INTEGER NOT NULL,
    idUser INTEGER NOT NULL,
    FOREIGN KEY (idPost) REFERENCES posts(id),
    FOREIGN KEY (idUser) REFERENCES users(id)
);`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// DeleteTableReactions with param pointer of dataBaseUser delete reactions in dataBase reactions Table
func DeleteTableReactions(db *sql.DB) {
	query := `DROP TABLE IF EXISTS reactions;`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// CreateTableTopics with param pointer of dataBaseUser create topics in dataBase topics Table
func CreateTableTopics() {
	query := `CREATE TABLE IF NOT EXISTS topics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		topicId INTEGER,
		FOREIGN KEY (topicId) REFERENCES posts(id)
	);`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// DeleteTableTopics with param pointer of dataBaseUser delete topics in dataBase topics Table
func DeleteTableTopics(db *sql.DB) {
	query := `DROP TABLE IF EXISTS topics;`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// InsertUser with param pointer of dataBaseUser and struct User
func InsertUser(user User) int {
	query := `INSERT INTO users (name, email, password, dateCreateAccount, imagePp, authority, connexionDate) 
				VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := DB.QueryRow(query, user.Name, user.Email, user.Password, user.DateCreateAccount, user.ImagePp, user.Authority, user.ConnexionDate).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// InsertPost with param pointer of dataBaseUser and struct Post and return the id of the Post
func InsertPost(post Post) int {
	query := `INSERT INTO posts (title, textContent, imgContent, datePost, idUser, topicId) 
				VALUES (?, ?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := DB.QueryRow(query, post.Title, post.TextContent, post.ImgContent, post.DatePost, post.IdUser, post.TopicId).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// InsertTopic with param pointer of dataBaseUser and struct Topic
func InsertTopic(topic Topic) int {
	query := `INSERT INTO topics (id, title, topicId) 
				VALUES (?, ?, ?) RETURNING id`
	var pk int
	err := DB.QueryRow(query, topic.Id, topic.Title, topic.TopicId).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// InsertReaction with param pointer of dataBaseUser and struct Reaction and return the id of the Reaction
func InsertReaction(reaction Reaction) int {
	query := `INSERT INTO reactions (likeOrDislike, reactionContent, idPost, IdUser) 
				VALUES (?, ?, ?, ?) RETURNING id`
	var pk int
	err := DB.QueryRow(query, reaction.LikeOrDislike, reaction.ReactionContent, reaction.IdPost, reaction.IdUser).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// InsertCommentary with param pointer of dataBaseUser and struct Commentary and return the id of the Commentary
func InsertCommentary(commentary Commentary) int {
	query := `INSERT INTO commentaries (dateCommentary, imgContent, CommentaryContent, idUser, IdPost) 
				VALUES (?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := DB.QueryRow(query, commentary.DateCommentary, commentary.ImgContent, commentary.CommentaryContent, commentary.IdUser, commentary.IdPost).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// SetConnexionDateUser with param pointer of dataBaseUser and struct User change connection time of one user in users tables
func SetConnexionDateUser(user User) string {
	query := `UPDATE users
	SET connexionDate = ?
	WHERE id = ?;`
	newConnexionDate := time.Now().Format("2006-01-02 15:04:05")
	_, err := DB.Exec(query, newConnexionDate, user.Id)
	if err != nil {
		log.Fatal(err)
	}
	return newConnexionDate
}

// TestUserForCreate with param pointer of dataBaseUser, a name and an email ,test if the username and email are unique and return true when account creation may be affected
func TestUserForCreate(name string, email string) bool {
	query := `SELECT COUNT(*) FROM users WHERE name = $1 OR email = $2`
	var count int
	err := DB.QueryRow(query, name, email).Scan(&count)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(count)
	if count != 0 {
		return false
	}
	return true
}

// ConnectAccount with param pointer of dataBaseUser and struct User test if the email and passWord are the same to the User struct and return true when there is a good account
func ConnectAccount(user User) (bool, error) {
	query := `SELECT name FROM users WHERE email = $1 AND password = $2`
	var nameIfAccountGood string
	err := DB.QueryRow(query, user.Email, user.Password).Scan(&nameIfAccountGood)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	fmt.Println(nameIfAccountGood)
	return true, nil
}

// CountLike with param pointer of dataBaseUser and struct Post return the number of like of post given
func CountLike(post Post) int {
	query := `SELECT COUNT(*) FROM reactions WHERE likeOrDislike = 1 AND idPost = ?`
	var likeCount int
	err := DB.QueryRow(query, post.Id).Scan(&likeCount)
	if err != nil {
		log.Fatal(err)
	}
	return likeCount
}

// CountDislike with param pointer of dataBaseUser and struct Post return the number of dislike of post given
func CountDislike(post Post) int {
	query := `SELECT COUNT(*) FROM reactions WHERE likeOrDislike = -1 AND idPost = ?`
	var disLikeCount int
	err := DB.QueryRow(query, post.Id).Scan(&disLikeCount)
	if err != nil {
		log.Fatal(err)
	}
	return disLikeCount
}

// DisplayUserPost with param pointer of dataBaseUser and struct User return []int
func DisplayUserPost(user User) []int {
	query := `SELECT title, textContent, imgContent, datePost FROM posts WHERE idUser = ?`
	rows, err := DB.Query(query, user.Id)
	if err != nil {
		log.Fatal(err)
	}

	var postsId []int

	for rows.Next() {
		var post Post
		var id int
		err := rows.Scan(&post.Id)
		if err != nil {
			log.Fatal(err)
		}
		postsId = append(postsId, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	return postsId
}

// DisplayUserLike with param pointer of dataBaseUser and struct User return []int of tje userLike
func DisplayUserLike(user User) []int {
	query := `SELECT p.id, p.title, p.imgContent, p.textContent
              FROM posts p 
              INNER JOIN reactions r ON p.id = r.idPost 
              WHERE r.idUser = ? AND r.likeOrDislike = 1 RETURN id`

	rows, err := DB.Query(query, user.Id)
	if err != nil {
		log.Fatal(err)
	}

	var postsId []int

	for rows.Next() {
		var post Post
		var id int
		err := rows.Scan(&post.Id)
		if err != nil {
			log.Fatal(err)
		}
		postsId = append(postsId, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	return postsId
}

// DisplayUserDislike with param pointer of dataBaseUser and struct User return []int of tje userDislike
func DisplayUserDislike(user User) []int {
	query := `SELECT p.id, p.title, p.imgContent, p.textContent
              FROM posts p 
              INNER JOIN reactions r ON p.id = r.idPost 
              WHERE r.idUser = ? AND r.likeOrDislike = -1 RETURN id`
	rows, err := DB.Query(query, user.Id)
	if err != nil {
		log.Fatal(err)
	}

	var postsId []int

	for rows.Next() {
		var post Post
		var id int
		err := rows.Scan(&post.Id)
		if err != nil {
			log.Fatal(err)
		}
		postsId = append(postsId, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	return postsId
}

// GetInfosUser with param pointer of dataBaseUser and email in string return *User or an error
func GetInfosUser(email string) (*User, error) {
	query := `SELECT name, email, imagePp, authority FROM users WHERE email = ?`
	row := DB.QueryRow(query, email)

	var user User
	err := row.Scan(&user.Name, &user.Email, &user.ImagePp, &user.Authority)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("no user with email %s found", email)
		}
		return nil, err
	}

	return &user, nil
}

// GetUser with param pointer of dataBaseUser and int id and return a Struct User
func GetUser(id int) User {
	query := `SELECT id, name, email, dateCreateAccount, imagePp, authority   FROM users WHERE id = ?`
	row := DB.QueryRow(query, id)

	var user User
	err := row.Scan(&user.Id, &user.Name, &user.Email, &user.DateCreateAccount, &user.ImagePp, &user.Authority)
	if err != nil {
		log.Fatal(err)
	}
	return user
}

// ListIdUser returns a slice of user IDs
func ListIdUser() []int {
	query := `SELECT id FROM users`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal(err)
	}

	var userId []int

	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal(err)
		}
		userId = append(userId, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	return userId
}

// GetTopic take int id and return a Struct Topic
func GetTopic(id int) Topic {
	query := `SELECT id, title, topicId FROM topics WHERE id = ?`
	row := DB.QueryRow(query, id)

	var topic Topic
	err := row.Scan(&topic.Id, &topic.Title, &topic.TopicId)
	if err != nil {
		log.Fatal(err)
	}
	return topic
}

// ListIdTopic returns a slice of topic IDs
func ListIdTopic() []int {
	query := `SELECT id FROM topics`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal(err)
	}

	var topicsId []int

	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal(err)
		}
		topicsId = append(topicsId, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	return topicsId
}

// GetPost take int id and return a Struct Post
func GetPost(id int) Post {
	query := `SELECT id, title, datePost, textContent, imgContent, topicId, idUser  FROM posts WHERE id = ?`
	row := DB.QueryRow(query, id)

	var post Post
	err := row.Scan(&post.Id, &post.Title, post.DatePost, &post.TextContent, &post.ImgContent, &post.TopicId, &post.IdUser)
	if err != nil {
		log.Fatal(err)
	}
	return post
}

// ListIdPost returns a slice of post IDs
func ListIdPost() []int {
	query := `SELECT id FROM posts`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal(err)
	}
	var postId []int
	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal(err)
		}
		postId = append(postId, id)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	return postId
}

// GetCommentary take int id and return a Struct Commentary
func GetCommentary(id int) Commentary {
	query := `SELECT id, dateCommentary, imgContent, CommentaryContent, idUser, idPost FROM commentaries WHERE id = ?`
	row := DB.QueryRow(query, id)
	var commentary Commentary
	err := row.Scan(&commentary.Id, &commentary.DateCommentary, commentary.ImgContent, commentary.CommentaryContent, &commentary.IdUser, &commentary.IdPost)
	if err != nil {
		log.Fatal(err)
	}
	return commentary
}

// ListIdCommentary returns a slice of Commentary IDs
func ListIdCommentary() []int {
	query := `SELECT id FROM commentaries`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal(err)
	}
	var commentariesId []int
	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal(err)
		}
		commentariesId = append(commentariesId, id)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	return commentariesId
}

// GetReaction take int id and return a Struct Reaction
func GetReaction(id int) Reaction {
	query := `SELECT id, likeOrDislike, reactionContent, idPost, idUser FROM reactions WHERE id = ?`
	row := DB.QueryRow(query, id)

	var reaction Reaction
	err := row.Scan(&reaction.Id, &reaction.LikeOrDislike, &reaction.ReactionContent, &reaction.IdPost, &reaction.IdUser)
	if err != nil {
		log.Fatal(err)
	}
	return reaction
}

// ListIdReaction returns a slice of Reaction IDs
func ListIdReaction() []int {
	query := `SELECT id FROM reactions`
	rows, err := DB.Query(query)
	if err != nil {
		log.Fatal(err)
	}
	var reactionsId []int
	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			log.Fatal(err)
		}
		reactionsId = append(reactionsId, id)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	return reactionsId
}

// GenerateNameUser generate a name for connexion
func GenerateNameUser() {
	name := "user" + strconv.Itoa(len(ListIdUser())+1)
	fmt.Println(name)
}

// UpdatePost take a Post and update post in the database based on its ID
func UpdatePost(post Post) error {
	query := `UPDATE posts SET title = ?, datePost = ?, textContent = ?, imgContent = ?, topicId = ? WHERE id = ?`
	_, err := DB.Exec(query, post.Title, post.DatePost, post.TextContent, post.ImgContent, post.TopicId, post.Id)
	if err != nil {
		return err
	}
	return nil
}

// UpdateReaction take a Reaction and update Reaction in the database based on its ID
func UpdateReaction(reaction Reaction) error {
	query := `UPDATE reactions SET likeOrDislike = ?, reactionContent = ? WHERE id = ?`
	_, err := DB.Exec(query, reaction.LikeOrDislike, reaction.ReactionContent, reaction.Id)
	if err != nil {
		return err
	}
	return nil
}

// UpdateCommentaries take a Commentary and update Reaction in the database based on its ID
func UpdateCommentaries(commentary Commentary) error {
	query := `UPDATE commentaries SET dateCommentary = ?, imgContent = ?, commentaryContent = ? WHERE id = ?`
	_, err := DB.Exec(query, commentary.DateCommentary, commentary.ImgContent, commentary.CommentaryContent, commentary.Id)
	if err != nil {
		return err
	}
	return nil
}

// UpdateUser take a User and update User in the database based on its ID
func UpdateUser(user User) error {
	query := `UPDATE users SET name = ?, email = ?, password = ? , dateCreatAccount = ?, imagePp = ?, authority = ?, connexionDate = ? WHERE id = ?`
	_, err := DB.Exec(query, user.Name, user.Email, user.Password, user.DateCreateAccount, user.ImagePp, user.Authority, user.ConnexionDate)
	if err != nil {
		return err
	}
	return nil
}

// DeleteCommentaryValue deletes a comment from the database based on its ID
func DeleteCommentaryValue(commentaryId int) error {
	query := `DELETE FROM commentaries WHERE id = ?`
	_, err := DB.Exec(query, commentaryId)
	if err != nil {
		return err
	}
	return nil
}

// DeleteReactionValue deletes a reaction from the database based on its ID
func DeleteReactionValue(reactionId int) error {
	query := `DELETE FROM reactions WHERE id = ?`
	_, err := DB.Exec(query, reactionId)
	if err != nil {
		return err
	}
	return nil
}

// DeletePostValue deletes a post from the database based on its ID
func DeletePostValue(postId int) error {
	query := `DELETE FROM posts WHERE id = ?`
	_, err := DB.Exec(query, postId)
	if err != nil {
		return err
	}
	return nil
}

// DeleteTopicValue deletes a topic from the database based on its ID
func DeleteTopicValue(topicId int) error {
	query := `DELETE FROM topics WHERE id = ?`
	_, err := DB.Exec(query, topicId)
	if err != nil {
		return err
	}
	return nil
}

//b2ffe8bfad82a21690198cf50c416dda0ef5015d51eed056e1ec80d297314bbf
//docker exec -ti pg-container psql -U postgres
//\c bdd
// \dt

// supp reactions, commentaries
