package main

import "fmt"

func mengurutkanMenurun(a, b *int) {
	/* I.S. terdefinisi bilangan bulat a dan b
	   F.S. nilai a > b, proses pertukaran nilai pada variabel a dan b mungkin dilakukan */
	var temp int
	if *a < *b {
		temp = *a
		*a = *b
		*b = temp
	}
}

func main() {
	var x, y int
	fmt.Scan(&x, &y)
	for x != y {
		mengurutkanMenurun(&x, &y)
		fmt.Println(x, y)
		fmt.Scan(&x, &y)
	}
}