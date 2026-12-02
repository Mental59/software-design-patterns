package main

import "fmt"

type Projector struct{}

func (p *Projector) On() {
	fmt.Println("Projector: turning on")
}

func (p *Projector) Off() {
	fmt.Println("Projector: turning off")
}

type SoundSystem struct{}

func (s *SoundSystem) On() {
	fmt.Println("Sound system: turning on")
}

func (s *SoundSystem) SetVolume(volume int) {
	fmt.Printf("Sound system: setting volume to %d\n", volume)
}

func (s *SoundSystem) Off() {
	fmt.Println("Sound system: turning off")
}

type DVDPlayer struct{}

func (d *DVDPlayer) On() {
	fmt.Println("DVD player: turning on")
}

func (d *DVDPlayer) Play(movie string) {
	fmt.Printf("DVD player: playing %s\n", movie)
}

func (d *DVDPlayer) Off() {
	fmt.Println("DVD player: turning off")
}

type HomeTheaterFacade struct {
	projector   *Projector
	soundSystem *SoundSystem
	dvdPlayer   *DVDPlayer
}

func NewHomeTheaterFacade() *HomeTheaterFacade {
	return &HomeTheaterFacade{
		projector:   &Projector{},
		soundSystem: &SoundSystem{},
		dvdPlayer:   &DVDPlayer{},
	}
}

func (h *HomeTheaterFacade) WatchMovie(movie string) {
	fmt.Println("Preparing home theater...")

	h.projector.On()
	h.soundSystem.On()
	h.soundSystem.SetVolume(50)
	h.dvdPlayer.On()
	h.dvdPlayer.Play(movie)
}

func (h *HomeTheaterFacade) EndMovie() {
	fmt.Println("Shutting down home theater...")

	h.dvdPlayer.Off()
	h.soundSystem.Off()
	h.projector.Off()
}

func main() {
	homeTheater := NewHomeTheaterFacade()

	homeTheater.WatchMovie("The Matrix")
	fmt.Println()

	homeTheater.EndMovie()
}
