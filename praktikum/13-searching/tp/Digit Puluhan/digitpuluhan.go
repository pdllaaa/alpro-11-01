package main

import "fmt"

type arrInt [100]int

// mengembalikan digit puluhan dari x
func puluhan(x int) int {
	return (x / 10) % 10
}

// mengembalikan indeks bilangan dengan digit puluhan terbesar.
// jika digit puluhan sama, pilih bilangan yang nilainya paling besar.
func idxPuluhanMax(A arrInt, n int) int {
	var idx int = 0
	var j int = 1
	for j < n {
		if puluhan(A[j]) > puluhan(A[idx]) {
			idx = j
		} else if puluhan(A[j]) == puluhan(A[idx]) && A[j] > A[idx] {
			idx = j
		}
		j = j + 1
	}
	return idx
}

// mengembalikan indeks bilangan dengan digit puluhan terkecil.
// jika digit puluhan sama, pilih bilangan yang nilainya paling kecil.
func idxPuluhanMin(A arrInt, n int) int {
	var idx int = 0
	var j int = 1
	for j < n {
		if puluhan(A[j]) < puluhan(A[idx]) {
			idx = j
		} else if puluhan(A[j]) == puluhan(A[idx]) && A[j] < A[idx] {
			idx = j
		}
		j = j + 1
	}
	return idx
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	var iMax int = idxPuluhanMax(A, n)
	var iMin int = idxPuluhanMin(A, n)

	fmt.Println("Digit puluhan terbesar:", A[iMax])
	fmt.Println("Digit puluhan terkecil:", A[iMin])
}