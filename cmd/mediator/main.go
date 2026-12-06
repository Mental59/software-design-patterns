package main

import "fmt"

type Mediator interface {
	SendMessage(message string, sender Colleague)
	Register(user Colleague)
}

type Colleague interface {
	GetName() string
	ReceiveMessage(message string, sender Colleague)
}

type ChatRoom struct {
	users []Colleague
}

func (c *ChatRoom) Register(user Colleague) {
	c.users = append(c.users, user)
}

func (c *ChatRoom) SendMessage(message string, sender Colleague) {
	for _, user := range c.users {
		if user != sender {
			user.ReceiveMessage(message, sender)
		}
	}
}

type User struct {
	name     string
	mediator Mediator
}

func (u *User) GetName() string {
	return u.name
}

func (u *User) SendMessage(message string) {
	fmt.Printf("%s sends: %s\n", u.name, message)
	u.mediator.SendMessage(message, u)
}

func (u *User) ReceiveMessage(message string, sender Colleague) {
	fmt.Printf("%s received from %s: %s\n", u.name, sender.GetName(), message)
}

type Bot struct {
	name     string
	mediator Mediator
}

func (b *Bot) GetName() string {
	return b.name
}

func (b *Bot) SendMessage(message string) {
	fmt.Printf("%s sends: %s\n", b.name, message)
	b.mediator.SendMessage(message, b)
}

func (b *Bot) ReceiveMessage(message string, sender Colleague) {
	fmt.Printf("%s (bot) received from %s: %s\n", b.name, sender.GetName(), message)
}

func main() {
	chatRoom := &ChatRoom{}

	alice := &User{name: "Alice", mediator: chatRoom}
	bob := &User{name: "Bob", mediator: chatRoom}
	bot := &Bot{name: "HelperBot", mediator: chatRoom}

	chatRoom.Register(alice)
	chatRoom.Register(bob)
	chatRoom.Register(bot)

	alice.SendMessage("Hello, everyone!")
	fmt.Println()

	bot.SendMessage("Hello! I'm a bot.")
}
