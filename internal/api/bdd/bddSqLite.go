package bdd

import (
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
	"log"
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

//var FilePath, _ = filepath.Abs("")

func HidePassWord(passWord string) string {
	//fmt.Println(passWord)
	passWordInByte := []byte(passWord)
	//fmt.Println(passWordInByte)

	// Hashing the password with the default cost of 10
	hashedPassword, err := bcrypt.GenerateFromPassword(passWordInByte, bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	//fmt.Println(string(hashedPassword))

	// Comparing the password with the hash
	err = bcrypt.CompareHashAndPassword(hashedPassword, passWordInByte)
	//fmt.Println(err) // nil means it is a match
	return string(hashedPassword)
}

func Connect() *sql.DB {
	connectStr := "postgres://postgres:secret@localhost:5432/bdd?sslmode=disable"
	db, err := sql.Open("postgres", connectStr)
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	return db
}

func unConnect(db *sql.DB) {
	err := db.Close()
	if err != nil {
		return
	}
}

func Test() {
	db := Connect()

	DeleteTableUsers(db)
	CreateTableUser(db)

	user := User{
		IdUser:            2,
		Name:              "coco",
		Email:             "email",
		PassWord:          HidePassWord("test"),
		DateCreateAccount: "2023-06-18",
		ImagePp:           "nil",
		ConnexionDate:     "2023-06-18",
	}
	insertUser(db, user)
	user2 := User{
		IdUser:            1,
		Name:              "cocoz",
		Email:             "emaile",
		PassWord:          HidePassWord("teste"),
		DateCreateAccount: "2023-06-18",
		ImagePp:           "nil",
		ConnexionDate:     "2023-06-18",
	}
	TestUserForCreate(db, user2)

	unConnect(db)

	/*



		pk := insertUser(db, user)
		fmt.Printf("IdUser: %d\n", pk)
		var idUser int
		var name string
		var email string
		var passWord string

		query := `SELECT idUser, name, email, passWord FROM users WHERE idUser = $1`
		err = db.QueryRow(query, pk).Scan(&idUser, &name, &email, &passWord)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("idUser: ", idUser)
		fmt.Println("name: ", name)
		fmt.Println("email: ", email)
		fmt.Println("passWord: ", passWord)

	*/

}

func CreateTableUser(db *sql.DB) {
	query := `CREATE TABLE IF NOT EXISTS users (
    idUser SERIAL PRIMARY KEY ,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    passWord TEXT NOT NULL,
    dateCreateAccount TIMESTAMP,
    imagePp TEXT,
    connexionDate TIMESTAMP
)`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

func DeleteTableUsers(db *sql.DB) {
	query := `DROP TABLE users`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

// TestUserForCreate test if the username and email are unique
func TestUserForCreate(db *sql.DB, user User) bool {
	query := `SELECT COUNT(*) FROM users WHERE name = $1 OR email = $2`
	var count int
	err := db.QueryRow(query, user.Name, user.Email).Scan(&count)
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
	query := `INSERT INTO users (idUser, name, email, passWord) 
				VALUES ($1, $2, $3, $4) RETURNING idUser`
	var pk int
	err := db.QueryRow(query, user.IdUser, user.Name, user.Email, user.PassWord).Scan(&pk)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Fatal("No rows found with ID ", pk)
		}
		log.Fatal(err)
	}
	return pk
}

/*
creer la meme bdd

-- Création de la table users si elle n'existe pas
CREATE TABLE IF NOT EXISTS users (
    idUser INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    passWord TEXT NOT NULL,
    dateCreateAccount DATE,
    imagePp TEXT,
    connexionDate DATETIME
);

-- Création de la table posts si elle n'existe pas
CREATE TABLE IF NOT EXISTS posts (
    idPost INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    time DATE,
    category TEXT NOT NULL,
    ImagePost TEXT,
    dateCreatePost DATE NOT NULL,
    idUserCreatePost INTEGER NOT NULL,
    FOREIGN KEY (idUserCreatePost) REFERENCES users(idUser)
);

-- Création de la table likes si elle n'existe pas
CREATE TABLE IF NOT EXISTS likes (
    idLikeOrDislike INTEGER PRIMARY KEY AUTOINCREMENT,
    idPost INTEGER NOT NULL,
    idUser INTEGER NOT NULL,
    like INTEGER DEFAULT 1,
    FOREIGN KEY (idPost) REFERENCES posts(idPost),
    FOREIGN KEY (idUser) REFERENCES users(idUser)
);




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
