package bdd

import (
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
	"log"
	"path/filepath"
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
	idPost            int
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
	newUser := User{
		Id:    1,
		Name:  "John Doe",
		Email: "johndoe@example.com",
		/*
			Password:          HidePassWord("password123"),

		*/
		Password:          "test",
		DateCreateAccount: time.Now(),
		ImagePp:           "profile.png",
		Authority:         1,
		ConnexionDate:     time.Now(),
	}
	newUser2 := User{
		Id:    2,
		Name:  "coco2",
		Email: "coco2@gmail.com",
		/*
			Password:          HidePassWord("password123"),

		*/
		Password:          "test",
		DateCreateAccount: time.Now(),
		ImagePp:           "profile.png",
		Authority:         1,
		ConnexionDate:     time.Now(),
	}
	newUser3 := User{

		Name:  "coco3",
		Email: "coco3@gmail.com",
		/*
			Password:          HidePassWord("password123"),

		*/
		Password:          "test",
		DateCreateAccount: time.Now(),
		ImagePp:           "profile.png",
		Authority:         1,
		ConnexionDate:     time.Now(),
	}
	newPost := Post{
		Id:          1,
		Title:       "Qualification France",
		TextContent: "test",
		ImgContent:  "",
		DatePost:    time.Now(),
		IdUser:      1,
		TopicId:     1,
	}
	newTopic := Topic{
		Id:      1,
		Title:   "FOOT",
		TopicId: 1,
	}
	newReaction := Reaction{
		Id:              1,
		LikeOrDislike:   1,
		ReactionContent: "",
		IdPost:          1,
		IdUser:          1,
	}
	newReaction2 := Reaction{
		Id:              2,
		LikeOrDislike:   -1,
		ReactionContent: "",
		IdPost:          1,
		IdUser:          2,
	}
	newCommentary := Commentary{
		Id:                1,
		DateCommentary:    time.Now(),
		ImgContent:        "",
		CommentaryContent: "trop bien",
		IdUser:            1,
		idPost:            1,
	}

	DB = Connect()

	DeleteTableTopics(DB)
	DeleteTableReactions(DB)
	DeleteTableCommentaries(DB)
	DeleteTablePosts(DB)
	DeleteTableUsers(DB)

	CreateTableUser(DB)
	CreateTablePosts(DB)
	CreateTableCommentaries(DB)
	CreateTableReactions(DB)
	CreateTableTopics(DB)

	InsertUser(DB, newUser)
	InsertPost(DB, newPost)
	InsertTopic(DB, newTopic)
	InsertReaction(DB, newReaction)
	InsertReaction(DB, newReaction2)
	InsertCommentary(DB, newCommentary)

	SetConnexionDateUser(DB, newUser)

	fmt.Println("connexion possible si = 1: ", TestUserForCreate(DB, "John Doe", "johndoe@example.com"))

	isConnected, err := ConnectAccount(DB, newUser)
	if err != nil {
		log.Fatal(err)
	}
	if isConnected {
		fmt.Println("Connexion réussie")
	} else {
		fmt.Println("Échec de la connexion")
	}

	likes := CountLike(DB, newPost)
	fmt.Printf("Post has %d likes.\n", likes)

	dislikes := CountDislike(DB, newPost)
	fmt.Printf("Post has %d dislikes.\n", dislikes)

	posts := DisplayUserPost(DB, newUser)

	for _, post := range posts {
		fmt.Printf("Id: %d\n", post)
	}

	email := "johndoe@example.com"

	user, _ := GetInfosUser(DB, email)
	fmt.Printf("Name: %s\nEmail: %s\nProfile Picture: %s\nAuthority Level: %d\n", user.Name, user.Email, user.ImagePp, user.Authority)

	InsertUser(DB, newUser2)
	InsertUser(DB, newUser3)

	likedPosts := DisplayUserLike(DB, newUser)
	fmt.Println("Posts liked by User:")
	for _, post := range likedPosts {
		fmt.Printf("ID: %d", post)
	}

	dislikedPosts := DisplayUserDislike(DB, newUser2)
	fmt.Println("Posts disliked by User:")
	for _, post := range dislikedPosts {
		fmt.Printf("ID: %d\n", post)
	}

	SearchUser(DB, 1)

	DisConnect(DB)

}

// CreateTableUser with param pointer of dataBaseUser create user in dataBase users Table
func CreateTableUser(db *sql.DB) {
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
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// DeleteTableUsers with param pointer of dataBaseUser delete the users Table in dataBase
func DeleteTableUsers(db *sql.DB) {
	query := `DROP TABLE IF EXISTS users;`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// CreateTablePosts with param pointer of dataBaseUser create user in dataBase posts Table
func CreateTablePosts(db *sql.DB) {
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
	_, err := db.Exec(query)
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

// CreateTableCommentaries with param pointer of dataBaseUser create commentaries in dataBase commentaries Table
func CreateTableCommentaries(db *sql.DB) {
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
	_, err := db.Exec(query)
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
func CreateTableReactions(db *sql.DB) {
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
	_, err := db.Exec(query)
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
func CreateTableTopics(db *sql.DB) {
	query := `CREATE TABLE IF NOT EXISTS topics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		topicId INTEGER,
		FOREIGN KEY (topicId) REFERENCES posts(id)
	);`
	_, err := db.Exec(query)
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
func InsertUser(db *sql.DB, user User) int {
	query := `INSERT INTO users (name, email, password, dateCreateAccount, imagePp, authority, connexionDate) 
				VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := db.QueryRow(query, user.Name, user.Email, user.Password, user.DateCreateAccount, user.ImagePp, user.Authority, user.ConnexionDate).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// InsertPost with param pointer of dataBaseUser and struct Post and return the id of the Post
func InsertPost(db *sql.DB, post Post) int {
	query := `INSERT INTO posts (title, textContent, imgContent, datePost, idUser, topicId) 
				VALUES (?, ?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := db.QueryRow(query, post.Title, post.TextContent, post.ImgContent, post.DatePost, post.IdUser, post.TopicId).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// InsertTopic with param pointer of dataBaseUser and struct Topic
func InsertTopic(db *sql.DB, topic Topic) int {
	query := `INSERT INTO topics (title, topicId) 
				VALUES (?, ?) RETURNING id`
	var pk int
	err := db.QueryRow(query, topic.Title, topic.TopicId).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// InsertReaction with param pointer of dataBaseUser and struct Reaction and return the id of the Reaction
func InsertReaction(db *sql.DB, reaction Reaction) int {
	query := `INSERT INTO reactions (likeOrDislike, reactionContent, idPost, IdUser) 
				VALUES (?, ?, ?, ?) RETURNING id`
	var pk int
	err := db.QueryRow(query, reaction.LikeOrDislike, reaction.ReactionContent, reaction.IdPost, reaction.IdUser).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// InsertCommentary with param pointer of dataBaseUser and struct Commentary and return the id of the Commentary
func InsertCommentary(db *sql.DB, commentary Commentary) int {
	query := `INSERT INTO commentaries (dateCommentary, imgContent, CommentaryContent, idUser, IdPost) 
				VALUES (?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := db.QueryRow(query, commentary.DateCommentary, commentary.ImgContent, commentary.CommentaryContent, commentary.IdUser, commentary.idPost).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

// SetConnexionDateUser with param pointer of dataBaseUser and struct User change connection time of one user in users tables
func SetConnexionDateUser(db *sql.DB, user User) string {
	query := `UPDATE users
	SET connexionDate = ?
	WHERE id = ?;`
	newConnexionDate := time.Now().Format("2006-01-02 15:04:05")
	_, err := db.Exec(query, newConnexionDate, user.Id)
	if err != nil {
		log.Fatal(err)
	}
	return newConnexionDate
}

// TestUserForCreate with param pointer of dataBaseUser, a name and an email ,test if the username and email are unique and return true when account creation may be affected
func TestUserForCreate(db *sql.DB, name string, email string) bool {
	query := `SELECT COUNT(*) FROM users WHERE name = $1 OR email = $2`
	var count int
	err := db.QueryRow(query, name, email).Scan(&count)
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
func ConnectAccount(db *sql.DB, user User) (bool, error) {
	query := `SELECT name FROM users WHERE email = $1 AND password = $2`
	var nameIfAccountGood string
	err := db.QueryRow(query, user.Email, user.Password).Scan(&nameIfAccountGood)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	fmt.Println(nameIfAccountGood)
	return true, nil
}

// CountLike with param pointer of dataBaseUser and struct Post return the number of like of post given
func CountLike(db *sql.DB, post Post) int {
	query := `SELECT COUNT(*) FROM reactions WHERE likeOrDislike = 1 AND idPost = ?`
	var likeCount int
	err := db.QueryRow(query, post.Id).Scan(&likeCount)
	if err != nil {
		log.Fatal(err)
	}
	return likeCount
}

// CountDislike with param pointer of dataBaseUser and struct Post return the number of dislike of post given
func CountDislike(db *sql.DB, post Post) int {
	query := `SELECT COUNT(*) FROM reactions WHERE likeOrDislike = -1 AND idPost = ?`
	var disLikeCount int
	err := db.QueryRow(query, post.Id).Scan(&disLikeCount)
	if err != nil {
		log.Fatal(err)
	}
	return disLikeCount
}

// DisplayUserPost with param pointer of dataBaseUser and struct User return []int
func DisplayUserPost(db *sql.DB, user User) []int {
	query := `SELECT title, textContent, imgContent, datePost FROM posts WHERE idUser = ?`
	rows, err := db.Query(query, user.Id)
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
func DisplayUserLike(db *sql.DB, user User) []int {
	query := `SELECT p.id, p.title, p.imgContent, p.textContent
              FROM posts p 
              INNER JOIN reactions r ON p.id = r.idPost 
              WHERE r.idUser = ? AND r.likeOrDislike = 1 RETURN id`

	rows, err := db.Query(query, user.Id)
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
func DisplayUserDislike(db *sql.DB, user User) []int {
	query := `SELECT p.id, p.title, p.imgContent, p.textContent
              FROM posts p 
              INNER JOIN reactions r ON p.id = r.idPost 
              WHERE r.idUser = ? AND r.likeOrDislike = -1 RETURN id`
	rows, err := db.Query(query, user.Id)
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
func GetInfosUser(db *sql.DB, email string) (*User, error) {
	query := `SELECT name, email, imagePp, authority FROM users WHERE email = ?`
	row := db.QueryRow(query, email)

	var user User
	err := row.Scan(&user.Name, &user.Email, &user.ImagePp, &user.Authority)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no user with email %s found", email)
		}
		return nil, err
	}

	return &user, nil
}

// SearchUser with param pointer of dataBaseUser and id and return a Struct User
func SearchUser(db *sql.DB, id int) User {
	query := `SELECT name, email, dateCreateAccount, imagePp, authority   FROM users WHERE id = ?`
	row := db.QueryRow(query, id)

	var user User
	err := row.Scan(&user.Name, &user.Email, &user.DateCreateAccount, &user.ImagePp, &user.Authority)
	if err != nil {
		log.Fatal(err)
	}
	return user
}

//b2ffe8bfad82a21690198cf50c416dda0ef5015d51eed056e1ec80d297314bbf
//docker exec -ti pg-container psql -U postgres
//\c bdd
// \dt

// faire fonction qui supp post, commentaire, like, dislike
//demander si retourner id pour likes, dislikes, post ou afficher direct ?
