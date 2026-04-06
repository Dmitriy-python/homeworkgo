package main

import "fmt"

func main() {

	usersMap := make(map[int]User)
	user1, _ := NewUser(1, "dim", "dim@mail.com", usersMap)
	user2, error := NewUser(3, "dim", "dim@mail.com", usersMap)
	fmt.Println(user1)
	fmt.Println(user2, error)
	GetUserById(1, usersMap)
	DeleteUserById(5, usersMap)
	GetUserById(1, usersMap)
	user1.UpdateName("Che tam kanat", usersMap)
	GetUserById(1, usersMap)

}

type User struct {
	ID    int
	Name  string
	Email string
}

func (u *User) UpdateName(NewName string, users map[int]User) {
	u.Name = NewName
	users[u.ID] = *u
}

func GetUserById(id int, users map[int]User) {
	if val, ok := users[id]; ok {
		fmt.Println(val)
	} else {
		fmt.Println("User not found")
	}

}

func DeleteUserById(id int, users map[int]User) {
	if _, ok := users[id]; ok {
		delete(users, id)
		fmt.Println("Deleted succsessfull")
	} else {
		fmt.Println("User not found")
	}
}

func NewUser(id int, name, email string, users map[int]User) (*User, error) {
	if _, exists := users[id]; exists {
		return nil, fmt.Errorf("user with id %d already exists", id)
	}
	for _, existing := range users {
		if existing.Email == email {
			return nil, fmt.Errorf("user with email already exists")
		}
	}
	user := User{
		ID:    id,
		Name:  name,
		Email: email,
	}
	users[id] = user
	return &user, nil
}
