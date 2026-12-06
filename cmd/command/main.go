package main

import "fmt"

type Command interface {
	Execute()
	Undo()
	GetName() string
}

type AppCommand struct {
	name        string
	application *Application
}

func (c *AppCommand) Execute() {
	c.application.ExecuteCommand(c)
}

func (c *AppCommand) Undo() {}

func (c *AppCommand) GetName() string {
	return c.name
}

type CreateCommand struct {
	AppCommand
}

func (c *CreateCommand) Execute() {
	fmt.Printf("Executing create command\n")
	c.AppCommand.Execute()
}
func (c *CreateCommand) Undo() {
	fmt.Printf("Undoing create command\n")
	c.AppCommand.Undo()
}

type DeleteCommand struct {
	AppCommand
}

func (c *DeleteCommand) Execute() {
	fmt.Printf("Executing delete command\n")
	c.AppCommand.Execute()
}
func (c *DeleteCommand) Undo() {
	fmt.Printf("Undoing delete command\n")
	c.AppCommand.Undo()
}

type UndoCommand struct {
	AppCommand
}

func (c *UndoCommand) Execute() {
	fmt.Printf("Executing undo command\n")
	c.application.UndoLastCommand()
}

type CommandHistory struct {
	history []Command
}

func (h *CommandHistory) Push(command Command) {
	h.history = append(h.history, command)
}

func (h *CommandHistory) Pop() Command {
	l := len(h.history)
	if l == 0 {
		return nil
	}

	lastElem := h.history[l-1]
	h.history = h.history[:l-1]
	return lastElem
}

type Application struct {
	commandHistory CommandHistory
}

func (a *Application) ExecuteCommand(command Command) {
	a.commandHistory.Push(command)
}

func (a *Application) UndoLastCommand() {
	command := a.commandHistory.Pop()
	if command == nil {
		fmt.Printf("No commands to undo\n")
		return
	}

	command.Undo()
	fmt.Printf("Command %s is undone\n", command.GetName())
}

func GetCommands(app *Application) []Command {
	return []Command{
		&CreateCommand{
			name:        "Create command 1",
			application: app,
		},
		&DeleteCommand{
			name:        "Delete command 2",
			application: app,
		},
		&UndoCommand{
			name:        "Undo command 3",
			application: app,
		},
		&UndoCommand{
			name:        "Undo command 4",
			application: app,
		},
	}
}

func main() {
	app := Application{
		commandHistory: CommandHistory{
			history: make([]Command, 0, 1024),
		},
	}
	for _, command := range GetCommands(&app) {
		command.Execute()
	}
}
