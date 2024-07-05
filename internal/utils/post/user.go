package post

import "time"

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
