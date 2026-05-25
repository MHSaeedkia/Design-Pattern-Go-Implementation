package main

import "fmt"

type ChatRoomMediator interface {
	ShowMessage(user *User, message string)
}

type chatRoom struct{}

func (c *chatRoom) ShowMessage(user *User, message string) {
	fmt.Printf("[%s]: %s\n", user.name, message)
}

type User struct {
	name     string
	chatRoom ChatRoomMediator
}

func (u *User) GetName() string {
	return u.name
}

func (u *User) Send(message string) {
	u.chatRoom.ShowMessage(u, message)
}

func main() {
	fmt.Println("Hello Mediator Pattern")

	chatRoom := &chatRoom{}

	user1 := User{"user1", chatRoom}
	user2 := User{"user2", chatRoom}

	user1.Send("Hi body")
	user2.Send("Hi there!")

}
