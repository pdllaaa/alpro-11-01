package main

import "fmt"

func konversiBerat(kg float64, gram, ons, pon *float64) {
	/* I.S. terdefinisi bilangan riil kg yang menyatakan berat dalam kilogram
	   F.S. gram, ons, dan pon berisi hasil konversi dari kg */
	*gram = kg * 1000
	*ons = *gram / 100
	*pon = *gram / 500
}

func main() {
	var kg, g, o, p float64
	fmt.Scan(&kg)
	konversiBerat(kg, &g, &o, &p)
	fmt.Printf("%vg %v ons %v pon\n", g, o, p)
}