package main

import "fmt"

type IComponent interface {
	SetContainer(IComponent)
	Click()
}

type Component struct {
	name      string
	container IComponent
}

func (c *Component) SetContainer(container IComponent) {
	c.container = container
}
func (c *Component) Click() {
	if c.container != nil {
		c.container.Click()
	}
}

type Panel struct {
	Component
}

func (p *Panel) Click() {
	fmt.Printf("Clicking the panel %s\n", p.name)
	p.Component.Click()
}

type Button struct {
	Component
}

func (b *Button) Click() {
	fmt.Printf("Clicking the button %s\n", b.name)
	b.Component.Click()
}

type Dialog struct {
	Component
}

func (d *Dialog) Click() {
	fmt.Printf("Clicking the dialog %s\n", d.name)
	d.Component.Click()
}

func main() {
	dialog := Dialog{name: "Dialog"}
	panel := Panel{name: "Panel"}
	okButton := Button{name: "OK Button"}
	cancelButton := Button{name: "Cancel Button"}

	panel.SetContainer(&dialog)
	okButton.SetContainer(&panel)
	cancelButton.SetContainer(&panel)

	okButton.Click()
}
