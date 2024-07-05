package utils

import "math/rand"

var profilePictures = []string{
	"https://media.flysurf.com/images/avatar_dragon_22_06_2020_14_55_20.png",
}

func GetRandomProfilePicture() string {
	return profilePictures[rand.Intn(len(profilePictures))]
}
