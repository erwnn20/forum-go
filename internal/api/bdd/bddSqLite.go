package bdd

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/utils/post"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
	"log"
	"path/filepath"
	"time"
)

type User = post.User
type Topic = post.Topic
type Post = post.Post
type Commentary = post.Commentary
type Reaction struct {
	Id              int
	LikeOrDislike   int
	ReactionContent string
	IdPost          int
	IdUser          int
}

var FilePath, _ = filepath.Abs("")
var DB *sql.DB

func InitBdd() {
	DB = Connect()
}

// HidePassWord crypt the passWord
func HidePassWord(password string) string {
	passWordInByte := []byte(password)

	hashedPassword, err := bcrypt.GenerateFromPassword(passWordInByte, bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}

	// Comparing the password with the hash
	err = bcrypt.CompareHashAndPassword(hashedPassword, passWordInByte)
	if err != nil {
		fmt.Println(err)
	}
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

// CreateTableUser with param pointer of dataBaseUser create user in dataBase users Table
func CreateTableUser(db *sql.DB) {
	query := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		dateCreateAccount DATE NOT NULL,
		imagePp TEXT,
		authority INTEGER,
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

// DisplayUserPost with param pointer of dataBaseUser and struct User return []Post or an error
func DisplayUserPost(db *sql.DB, user User) ([]Post, error) {
	query := `SELECT title, textContent, imgContent, datePost FROM posts WHERE idUser = ?`
	rows, err := db.Query(query, user.Id)
	if err != nil {
		return nil, err
	}

	var posts []Post

	for rows.Next() {
		var post Post
		if err := rows.Scan(&post.Title, &post.TextContent, &post.ImgContent, &post.DatePost); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

// GetInfosUser with param pointer of dataBaseUser and email in string return *User or an error
func GetInfosUser(db *sql.DB, email string) (*User, error) {
	query := `SELECT id, name, email, imagePp, authority FROM users WHERE email = ?`
	row := db.QueryRow(query, email)

	var user User
	err := row.Scan(&user.Id, &user.Name, &user.Email, &user.ImagePp, &user.Authority)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no user with email %s found", email)
		}
		return nil, err
	}

	return &user, nil
}

func ResetDB(user bool, topic bool, post bool, comments bool, reaction bool) {
	InitBdd()

	if user {
		DeleteTableUsers(DB)
		CreateTableUser(DB)
	}

	if topic {
		DeleteTableTopics(DB)
		CreateTableTopics(DB)
	}

	if post {
		DeleteTablePosts(DB)
		CreateTablePosts(DB)
	}

	if comments {
		DeleteTableCommentaries(DB)
		CreateTableCommentaries(DB)
	}

	if reaction {
		DeleteTableReactions(DB)
		CreateTableReactions(DB)
	}
}
