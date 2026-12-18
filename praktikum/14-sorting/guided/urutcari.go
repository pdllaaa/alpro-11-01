package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	var i int
	fmt.Print("Data terurut:")
	for i = 0; i < n; i++ {
		fmt.Print(" ", A[i])
	}
	fmt.Println()
}

func insertionSortAsc(A *arrInt, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && A[j] > temp {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, idx int
	kiri = 0
	kanan = n - 1
	idx = -1
	*langkah = 0
	for kiri <= kanan && idx == -1 {
		tengah = (kiri + kanan) / 2
		*langkah++
		if A[tengah] == x {
			idx = tengah
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n, q, i, x, idx, langkah int

	fmt.Scan(&n)
	inputData(&A, n)
	insertionSortAsc(&A, n)
	printData(A, n)

	fmt.Scan(&q)
	for i = 0; i < q; i++ {
		fmt.Scan(&x)
		idx = binarySearch(A, n, x, &langkah)
		if idx != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", x, idx, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", x, langkah)
		}
	}
}