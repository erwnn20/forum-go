package post

var userList []*User

type User struct {
	ID   int
	Name string
}

func NewUser(name string) *User {
	var newUser = &User{Name: name}
	newUser.ID = len(userList)
	userList = append(userList, newUser)
	return newUser
}

func getUserById(ID int) *User {
	for _, user := range userList {
		if user.ID == ID {
			return user
		}
	}
	return nil
}
