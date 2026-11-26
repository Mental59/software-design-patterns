package main

import "fmt"

type House struct {
	NumWalls   uint32
	NumWindows uint32
	NumDoors   uint32
	HasRoof    bool
	HasGarage  bool
	HasPool    bool
	HasGarden  bool
}

type IBuilder interface {
	Reset()
	BuildWalls(uint32)
	BuildWindows(uint32)
	BuildDoors(uint32)
	BuildRoof()
	BuildGarage()
	BuildPool()
	BuildGarden()
}

type HouseBuilder struct {
	house House
}

func (b *HouseBuilder) Reset() {
	b.house = House{}
}
func (b *HouseBuilder) BuildWalls(numWalls uint32) {
	b.house.NumWalls = numWalls
}
func (b *HouseBuilder) BuildWindows(numWindows uint32) {
	b.house.NumWindows = numWindows
}
func (b *HouseBuilder) BuildDoors(numDoors uint32) {
	b.house.NumDoors = numDoors
}
func (b *HouseBuilder) BuildRoof() {
	b.house.HasRoof = true
}
func (b *HouseBuilder) BuildGarage() {
	b.house.HasGarage = true
}
func (b *HouseBuilder) BuildPool() {
	b.house.HasPool = true
}
func (b *HouseBuilder) BuildGarden() {
	b.house.HasGarden = true
}
func (b *HouseBuilder) GetHouse() House {
	return b.house
}

type Director struct{}

func (d Director) MakeSimpleHouse(builder IBuilder) {
	builder.Reset()
	builder.BuildWalls(4)
	builder.BuildWindows(2)
	builder.BuildDoors(1)
	builder.BuildRoof()
}
func (d Director) MakeCoolHouse(builder IBuilder) {
	builder.Reset()
	builder.BuildWalls(8)
	builder.BuildWindows(4)
	builder.BuildDoors(2)
	builder.BuildRoof()
	builder.BuildGarage()
	builder.BuildGarden()
	builder.BuildPool()
}

func main() {
	director := Director{}
	houseBuilder := HouseBuilder{}

	director.MakeSimpleHouse(&houseBuilder)
	simpleHouse := houseBuilder.GetHouse()

	director.MakeCoolHouse(&houseBuilder)
	coolHouse := houseBuilder.GetHouse()

	fmt.Println(simpleHouse)
	fmt.Println(coolHouse)
}
