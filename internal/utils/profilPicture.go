package utils

import "math/rand"

// List of predefined profile picture URLs
var profilePictures = []string{
	"https://media.flysurf.com/images/avatar_dragon_22_06_2020_14_55_20.png",
}

// GetRandomProfilePicture returns a random profile picture URL from the list
func GetRandomProfilePicture() string {
	if len(profilePictures) == 0 {
		return ""
	}
	return profilePictures[rand.Intn(len(profilePictures))]
}
