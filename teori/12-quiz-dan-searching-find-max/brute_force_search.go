package main

import "fmt"

const NMAX = 2021

type tabInt [NMAX - 1]int

func minimum(T *tabInt, n int) int {
	var min int
	var k int

	min = T[0]
	k = 0

	for i := 1; i < n; i++ {
		if T[i] < min {
			min = T[i]
			k = i + 1
		}
	}
	return k
}

func main() {
	var T tabInt
	var n int

	// input jumlah elemen
	fmt.Println("Masukkan jumlah elemen: ")
	fmt.Print("n = ")
	fmt.Scanln(&n)

	// input elemen array
	for i := 0; i < n; i++ {
		fmt.Print("T[", i, "] = ")
		fmt.Scanln(&T[i])
	}

	// mencari indeks elemen minimum
	k := minimum(&T, n)
	fmt.Println("Indeks elemen minimum: ", k)
}