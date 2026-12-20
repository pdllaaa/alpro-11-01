package main

import "fmt"

func hitungluas(alas int, tinggi int, luas *float64) {
	*luas = float64(alas*tinggi) / 2.0
}

func main() {
	var N, i, a, t int
	var hasil float64
	fmt.Scan(&N)
	for i = 0; i < N; i++ {
		fmt.Scan(&a, &t)
		hitungluas(a, t, &hasil)
		fmt.Println(hasil)
	}
}