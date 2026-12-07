package main

import (
	"fmt"
	"math"
)

type Visitor interface {
	visitForSquare(*Square)
	visitForCircle(*Circle)
	visitForRectangle(*Rectangle)
}

type Shape interface {
	getType() string
	accept(Visitor)
}

type Square struct {
	side float64
}

func (s *Square) accept(v Visitor) {
	v.visitForSquare(s)
}

type Circle struct {
	radius float64
}

func (c *Circle) accept(v Visitor) {
	v.visitForCircle(c)
}

type Rectangle struct {
	a float64
	b float64
}

func (t *Rectangle) accept(v Visitor) {
	v.visitForRectangle(t)
}

type AreaCalculator struct {
	area float64
}

func (c *AreaCalculator) visitForSquare(s *Square) {
	c.area = s.side * s.side
}
func (c *AreaCalculator) visitForCircle(s *Circle) {
	c.area = math.Pi * s.radius * s.radius
}
func (c *AreaCalculator) visitForRectangle(s *Rectangle) {
	c.area = s.a * s.b
}

type PerimeterCalculator struct {
	perimeter float64
}

func (c *PerimeterCalculator) visitForSquare(s *Square) {
	c.perimeter = 4.0 * s.side
}
func (c *PerimeterCalculator) visitForCircle(s *Circle) {
	c.perimeter = 2.0 * math.Pi * s.radius
}
func (c *PerimeterCalculator) visitForRectangle(s *Rectangle) {
	c.perimeter = 2.0 * (s.a + s.b)
}

func main() {
	square := Square{side: 5.0}
	rect := Rectangle{a: 2.0, b: 4.0}
	circle := Circle{radius: 3.0}

	areaCalculator := AreaCalculator{}
	perimeterCalculator := PerimeterCalculator{}

	square.accept(&areaCalculator)
	square.accept(&perimeterCalculator)

	fmt.Printf(
		"Square: perimeter=%f, area=%f\n",
		perimeterCalculator.perimeter,
		areaCalculator.area,
	)

	rect.accept(&areaCalculator)
	rect.accept(&perimeterCalculator)

	fmt.Printf(
		"Rectangle: perimeter=%f, area=%f\n",
		perimeterCalculator.perimeter,
		areaCalculator.area,
	)

	circle.accept(&areaCalculator)
	circle.accept(&perimeterCalculator)

	fmt.Printf(
		"Circle: perimeter=%f, area=%f\n",
		perimeterCalculator.perimeter,
		areaCalculator.area,
	)
}
