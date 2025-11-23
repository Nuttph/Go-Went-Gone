package main

import (
	"fmt"
	"math"
)

type CalArea interface {
	Area() float64
}

type Square struct {
	Side float64
}

type Rectangle struct {
	Length float64
	Width  float64
}

type Circle struct {
	Radius float64
}

func (s Square) Area() {
	fmt.Println(s.Side * s.Side)
}

func (r Rectangle) Area() {
	fmt.Println(r.Length * r.Width)
}

func (c Circle) Area() {
	fmt.Println(math.Pi * c.Radius * c.Radius)
}

func calArea() {
	square := Square{Side: 5}
	rectangle := Rectangle{Length: 4, Width: 6}
	circle := Circle{Radius: 3}
	square.Area()
	rectangle.Area()
	circle.Area()
}
