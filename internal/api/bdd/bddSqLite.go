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
	PassWord          string
	DateCreateAccount time.Time
	ImagePp           string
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
var BddId *sql.DB

func InitBdd() {
	BddId = Connect()
}

// HidePassWord crypt the passWord
func HidePassWord(passWord string) string {
	passWordInByte := []byte(passWord)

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
		Id:                1,
		Name:              "John Doe",
		Email:             "johndoe@example.com",
		PassWord:          HidePassWord("password123"),
		DateCreateAccount: time.Now(),
		ImagePp:           "profile.png",
		ConnexionDate:     time.Now(),
	}
	newPost := Post{
		Id:          1,
		Title:       "Qualification France",
		TextContent: "test",
		ImgContent:  "",
		DatePost:    time.Now(), /*.Format("2006-01-02 15:04:05")*/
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
		LikeOrDislike:   0,
		ReactionContent: "",
		IdPost:          1,
		IdUser:          1,
	}
	newCommentary := Commentary{
		Id:                1,
		DateCommentary:    time.Now(),
		ImgContent:        "",
		CommentaryContent: "trop bien",
		IdUser:            1,
		idPost:            1,
	}

	db := Connect()
	DeleteTableTopics(db)
	DeleteTableReactions(db)
	DeleteTableCommentaries(db)
	DeleteTablePosts(db)
	DeleteTableUsers(db)

	CreateTableUser(db)
	CreateTablePosts(db)
	CreateTableCommentaries(db)
	CreateTableReactions(db)
	CreateTableTopics(db)

	userID := InsertUser(db, newUser)
	fmt.Printf("New user ID: %d\n", userID)

	postId := InsertPost(db, newPost)
	fmt.Printf("New Post ID: %d\n", postId)

	topicId := InsertTopic(db, newTopic)
	fmt.Printf("New topic ID: %d\n", topicId)

	reactionId := InsertReaction(db, newReaction)
	fmt.Printf("New reaction ID: %d\n", reactionId)

	commentaryId := InsertCommentary(db, newCommentary)
	fmt.Printf("New commentary ID: %d\n", commentaryId)

	connexion := SetConnexionDateUser(db, newUser)
	fmt.Printf("New connexion: %s\n", connexion)

	TestUserForCreate(db, "John Doe", "johndoe@example.com")

	ConnectAccount(db, newUser)

	DisConnect(db)

}

// CreateTableUser with param pointer of dataBaseUser create user in dataBase users Table
func CreateTableUser(db *sql.DB) {
	query := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE,
		passWord TEXT NOT NULL,
		dateCreateAccount DATE NOT NULL,
		imagePp TEXT,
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
	query := `INSERT INTO users (name, email, passWord, dateCreateAccount, imagePp, connexionDate) 
				VALUES (?, ?, ?, ?, ?, ?) RETURNING id`
	var pk int
	err := db.QueryRow(query, user.Name, user.Email, user.PassWord, user.DateCreateAccount, user.ImagePp, user.ConnexionDate).Scan(&pk)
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

// SetConnexionDateUser change connection time of one user in users tables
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

// TestUserForCreate test if the username and email are unique and return true when account creation may be affected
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

// ConnectAccount test if the email and passWord are the same to the User struct and return true when there is a good account
func ConnectAccount(db *sql.DB, user User) bool {
	query := `SELECT name FROM users WHERE email = $1 OR passWord = $2`
	var nameIfAccountGood string
	err := db.QueryRow(query, user.Email, user.PassWord).Scan(&nameIfAccountGood)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(nameIfAccountGood)
	if len(nameIfAccountGood) != 0 {
		return true
	}
	return false

}

/*
-- Création de la table users si elle n'existe pas
query := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE,
		passWord TEXT NOT NULL,
		dateCreateAccount DATE NOT NULL,
		imagePp TEXT,
		connexionDate DATE
	);`

-- Création de la table posts si elle n'existe pas
query := `CREATE TABLE IF NOT EXISTS posts(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
	topicId TEXT NOT NULL,
	textContent TEXT,
	imgPost TEXT,
  	datePost DATE NOT NULL,
  	idUser INTEGER NOT NULL,
  	FOREIGN KEY (idUser) REFERENCES users(iD)
	);`

-- Création de la table commentaries si elle n'existe pas
query := `CREATE TABLE IF NOT EXISTS commentaries(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    idUser INTEGER NOT NULL,
    idPost INTEGER NOT NULL,
    dateCommentary DATE NOT NULL,
	imgContent TEXT,
	textContent TEXT,
    FOREIGN KEY (idUser) REFERENCES users(id),
    FOREIGN KEY (idPost) REFERENCES posts(id)
);`

-- Création de la table reactions si elle n'existe pas
query := `CREATE TABLE IF NOT EXISTS reactions(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    idPost INTEGER NOT NULL,
    idUser INTEGER NOT NULL,
    likeOrDislike INTEGER DEFAULT 0,
    reaction TEXT,
    FOREIGN KEY (idPost) REFERENCES posts(id),
    FOREIGN KEY (idUser) REFERENCES users(id)
);`


*/
//b2ffe8bfad82a21690198cf50c416dda0ef5015d51eed056e1ec80d297314bbf
//docker exec -ti pg-container psql -U postgres
//\c bdd
// \dt

//fonction set et update
