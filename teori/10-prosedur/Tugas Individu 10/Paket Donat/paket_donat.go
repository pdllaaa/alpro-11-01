package main

import "fmt"

func kemasDonat(total int, p12, p6, p1 *int) {
	var sisa int
	*p12 = total / 12
	sisa = total % 12
	*p6 = sisa / 6
	*p1 = sisa % 6
}

func main() {
	var total, a, b, c int
	fmt.Scan(&total)
	kemasDonat(total, &a, &b, &c)
	fmt.Println(a, "paket isi 12")
	fmt.Println(b, "paket isi 6")
	fmt.Println(c, "satuan")
}