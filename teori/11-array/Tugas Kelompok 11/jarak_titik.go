package main

import (
	"fmt"
	"math"
)

type titik struct {
	x, y float64
}

func akar(x float64) float64 {
	return math.Sqrt(x)
}

// jarak mengembalikan jarak antara titik P1 dan P2
func jarak(p1, p2 titik) float64 {
	dx := p1.x - p2.x
	dy := p1.y - p2.y
	return akar(dx*dx + dy*dy)
}

func main() {
	var p1, p2 titik
	fmt.Scan(&p1.x, &p1.y, &p2.x, &p2.y)
	fmt.Println(jarak(p1, p2))
}