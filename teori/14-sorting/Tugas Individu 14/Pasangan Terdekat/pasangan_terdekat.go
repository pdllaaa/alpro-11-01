package main

import "fmt"

const NMAX = 1000

type tabInt [NMAX]int

func bacaArray(A *tabInt, N *int) {
	var i int
	fmt.Scan(N)
	for i = 0; i < *N; i++ {
		fmt.Scan(&A[i])
	}
}

func insertionSort(A *tabInt, N int) {
	var pass, i, temp int
	pass = 1
	for pass <= N-1 {
		i = pass
		temp = A[pass]
		for i > 0 && temp < A[i-1] {
			A[i] = A[i-1]
			i = i - 1
		}
		A[i] = temp
		pass = pass + 1
	}
}

func posisiTerdekat(A tabInt, N int) int {
	var idx, i int
	idx = 0
	for i = 1; i < N-1; i++ {
		if A[i+1]-A[i] < A[idx+1]-A[idx] {
			idx = i
		}
	}
	return idx
}

func tampilPasangan(A tabInt, idx int) {
	fmt.Println(A[idx], A[idx+1], A[idx+1]-A[idx])
}

func main() {
	var A tabInt
	var n int
	bacaArray(&A, &n)
	insertionSort(&A, n)
	tampilPasangan(A, posisiTerdekat(A, n))
}