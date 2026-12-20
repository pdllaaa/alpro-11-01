package main

import "fmt"

// hasil -> 0x12344 -> false -> pass by reference
// a -> 0x12345 -> false -> pass by reference
// b -> 10 -> pass by value
func cekSama(hasil *bool, a *int, b int) {
	*a = 11
	b = 11
	*hasil = *a == b
	fmt.Println(*hasil)
}

// a = 10 kemudian b = 5 maka di false
// a = 10 kemudian b = 10 maka di true

func main() {
	var a, b int
	var hasil bool
	a = 10
	b = 10
	hasil = false
	// &hasil -> 0x12344 -> false
	// &a -> 0x12345 -> 10
	// b -> 10
	cekSama(&hasil, &a, b) // prosedur dengan pass by reference untuk hasil dan pass by value untuk a, b
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(hasil)
}

// false -> true
// 11 -> 11
// 10 -> 10
// false -> true