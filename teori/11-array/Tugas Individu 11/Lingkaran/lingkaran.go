package main

import "fmt"

const PI = 3.14

type geoCircle struct {
	area, circumference float64
}

type circle struct {
	radius   float64
	color    string
	property geoCircle
}

// I.S. data lingkaran siap pada piranti masukan (radius dan color)
// F.S. radius dan color terisi dari masukan
func isiData(lingkaran *circle) {
	fmt.Scan(&lingkaran.radius, &lingkaran.color)
}

// I.S. terdefinisi radius dan color
// F.S. area dan circumference berisi luas dan keliling
func hitung(lingkaran *circle) {
	lingkaran.property.area = PI * lingkaran.radius * lingkaran.radius
	lingkaran.property.circumference = 2 * PI * lingkaran.radius
}

func main() {
	var lingkaran circle
	isiData(&lingkaran)
	hitung(&lingkaran)
	// %.10g membuang sisa pembulatan floating point (153.86, bukan 153.86000000000001)
	fmt.Printf("%.10g %.10g\n", lingkaran.property.area, lingkaran.property.circumference)
}