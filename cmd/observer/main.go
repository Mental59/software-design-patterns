package main

import "fmt"

type EventListener interface {
	Update(string)
}

type EventManager struct {
	listeners map[uint]EventListener
	nextID    uint
}

func NewEventManager() *EventManager {
	return &EventManager{
		listeners: make(map[uint]EventListener),
		nextID:    0,
	}
}

func (m *EventManager) Subscribe(listener EventListener) func() {
	id := m.nextID
	m.nextID++

	m.listeners[id] = listener
	return func() {
		delete(m.listeners, id)
	}
}

func (m *EventManager) Notify(message string) {
	for _, listener := range m.listeners {
		listener.Update(message)
	}
}

type NewsPublisher struct {
	Events *EventManager
}

func (p *NewsPublisher) PublishNews(message string) {
	fmt.Printf("Publishing news: %s\n", message)
	p.Events.Notify(message)
}

type User struct {
	name string
}

func (u *User) Update(message string) {
	fmt.Printf("User %s received message %s\n", u.name, message)
}

type App struct {
	name string
}

func (a *App) Update(message string) {
	fmt.Printf("Application %s received message %s\n", a.name, message)
}

func main() {
	publisher := NewsPublisher{
		Events: NewEventManager(),
	}

	user := User{name: "Bob"}
	app := App{name: "News tracker"}

	publisher.Events.Subscribe(&user)
	unsubscribeApp := publisher.Events.Subscribe(&app)

	publisher.PublishNews("Some hot news")

	unsubscribeApp()

	publisher.PublishNews("Other hot news")
}
