package main

import "fmt"

type TrafficLightState interface {
	Next(light *TrafficLight)
	GetColor() string
}

type RedState struct{}

func (s *RedState) Next(light *TrafficLight) {
	fmt.Println("Switching from red to green")
	light.SetState(&GreenState{})
}
func (s *RedState) GetColor() string {
	return "Red"
}

type GreenState struct{}

func (s *GreenState) Next(light *TrafficLight) {
	fmt.Println("Switching from green to yellow")
	light.SetState(&YellowState{})
}
func (s *GreenState) GetColor() string {
	return "Green"
}

type YellowState struct{}

func (s *YellowState) Next(light *TrafficLight) {
	fmt.Println("Switching from yellow to red")
	light.SetState(&RedState{})
}
func (s *YellowState) GetColor() string {
	return "Yellow"
}

type TrafficLight struct {
	state TrafficLightState
}

func NewTrafficLight() *TrafficLight {
	return &TrafficLight{
		state: &RedState{},
	}
}

func (t *TrafficLight) SetState(state TrafficLightState) {
	t.state = state
}
func (t *TrafficLight) Next() {
	t.state.Next(t)
}
func (t *TrafficLight) GetColor() string {
	return t.state.GetColor()
}

func main() {
	light := NewTrafficLight()

	for range 6 {
		fmt.Println("Current color:", light.GetColor())
		light.Next()
	}
}
