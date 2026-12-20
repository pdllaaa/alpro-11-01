package main

import "fmt"

// Tipe Bentukan Alias
type bilangan int
type desimal float64

func main() {
	var x bilangan = 5
	var y desimal = 3.14

	fmt.Println(x)
	fmt.Println(y)
}

// Biodata -> Nama, Hobi, Umur, Alamat
type book struct {
	Title  string
	Author string
	Pages  int
}