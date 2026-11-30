package main

import "fmt"

type titik struct {
	x, y float64
}

func tengah(p1, p2 titik) titik {
	var t titik
	t.x = (p1.x + p2.x) / 2
	t.y = (p1.y + p2.y) / 2
	return t
}

func main() {
	var a, b, m titik
	fmt.Scan(&a.x, &a.y, &b.x, &b.y)
	m = tengah(a, b)
	fmt.Println(m.x, m.y)
}