package bdd

import (
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
	"log"
	"path/filepath"
)

type User struct {
	IdUser            int
	Name              string
	Email             string
	PassWord          string
	DateCreateAccount string
	ImagePp           string
	ConnexionDate     string
}

var FilePath, _ = filepath.Abs("")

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

	db := Connect()
	DeleteTablePosts(db)
	DeleteTableUsers(db)
	DeleteTableCommentaries(db)
	DeleteTableReactions(db)

	CreateTableUser(db)
	CreateTablePosts(db)
	CreateTableCommentaries(db)
	CreateTableReactions(db)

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
	topicId TEXT NOT NULL,
	textContent TEXT,
	imgPost TEXT,
  	datePost DATE NOT NULL,
  	idUser INTEGER NOT NULL,
  	FOREIGN KEY (idUser) REFERENCES users(iD)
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
    idUser INTEGER NOT NULL,
    idPost INTEGER NOT NULL,
    dateCommentary DATE NOT NULL,
	imgContent TEXT,
	textContent TEXT,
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
    idPost INTEGER NOT NULL,
    idUser INTEGER NOT NULL,
    likeOrDislike INTEGER DEFAULT 0,
    reaction TEXT,
    FOREIGN KEY (idPost) REFERENCES posts(id),
    FOREIGN KEY (idUser) REFERENCES users(id)
);`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// DeleteTableReactions with param pointer of dataBaseUser create reactions in dataBase reactions Table
func DeleteTableReactions(db *sql.DB) {
	query := `DROP TABLE IF EXISTS reactions;`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// TestUserForCreate test if the username and email are unique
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

// Test if the email
func ConnectAccount(db *sql.DB, user User) bool {
	query := `SELECT name, email FROM users WHERE email = $1 OR passWord = $2`
	var count int
	err := db.QueryRow(query, user.Email, user.PassWord).Scan(&count)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(count)
	if count != 0 {
		return false
	}
	return true

}

func insertUser(db *sql.DB, user User) int {
	query := `INSERT INTO users (name, email, passWord) 
				VALUES ($1, $2, $3) RETURNING idUser`
	var pk int
	err := db.QueryRow(query, user.Name, user.Email, user.PassWord).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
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




ajouter des valeurs dans le tables
-- Insérer ou remplacer un utilisateur dans la table users
INSERT OR REPLACE INTO users (idUser, name, email, password, dateCreateAccount, imagePp, connexionDate)
VALUES (1, "Corentin", "corentin.reyleroux@ynov.com", "test", "2024-06-21", "path/to/image", "2024-06-21 14:20:00");

-- Insérer un post dans la table posts avec l'idUserCreatePost correspondant à l'idUser
INSERT INTO posts (name, time, categorie, ImagePost, dateCreatePost, idUserCreatePost)
VALUES ("France-PAYS-BAS", "2024-06-21", "FOOT", "path/to/image", "2024-06-21", 1);  -- Notez que vous devez insérer directement l'ID de l'utilisateur, pas une chaîne "1"

-- Insérer une ligne dans la table likes
INSERT INTO likes (idPost, idUser, like)
VALUES (1,  1, 1   -- like : 1 pour like, 0 pour dislike
);


supprimer des valeurs dans les tables

DELETE FROM users
WHERE idUser = 1;
DELETE FROM posts
WHERE idPost = 1;
DELETE FROM likes
WHERE idUser = 1 AND idPost = 1;


moddifier des valeurs dans les tables

UPDATE posts
SET name = 'France--Pasy-Bas',
    categorie = 'FOOT'
WHERE idPost = 1;

*/
//b2ffe8bfad82a21690198cf50c416dda0ef5015d51eed056e1ec80d297314bbf
//docker exec -ti pg-container psql -U postgres
//\c bdd
// \dt
