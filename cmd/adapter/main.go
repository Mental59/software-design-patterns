package main

import "fmt"

// Computer - The client interface
type Computer interface {
	GetUsbAPort() string
}

// Client - the class that contains
// the business logic of the program
type Client struct{}

func (c Client) PlugUsbACable(computer Computer) {
	usbPort := computer.GetUsbAPort()
	fmt.Printf("Plugging a cable into the USB-A port %s\n", usbPort)
}

type WindowsComputer struct {
	usbAPort string
}

func (c WindowsComputer) GetUsbAPort() string {
	return c.usbAPort
}

type MacComputer struct {
	usbCPort string
}

func (c MacComputer) GetUsbCPort() string {
	return c.usbCPort
}

type MacComputerAdapter struct {
	macComputer *MacComputer
}

func (a MacComputerAdapter) GetUsbAPort() string {
	usbCPort := a.macComputer.GetUsbCPort()
	return a.ConvertUsbCToUsbA(usbCPort)
}

func (a MacComputerAdapter) ConvertUsbCToUsbA(usbCPort string) string {
	return fmt.Sprintf("USB-A-Adapter:%s", usbCPort)
}

func main() {
	client := Client{}

	windowsComputer := WindowsComputer{usbAPort: "USB-A-Port-A2F7E5B5"}
	macComputer := MacComputer{usbCPort: "USB-C-Port-4C5303A3"}
	macAdapter := MacComputerAdapter{macComputer: &macComputer}

	client.PlugUsbACable(windowsComputer)
	client.PlugUsbACable(macAdapter)
}
