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

func modus(A tabInt, N int) int {
	var hasil, maxFrek, frek, i int
	hasil = A[0]
	maxFrek = 1
	frek = 1
	for i = 1; i < N; i++ {
		if A[i] == A[i-1] {
			frek = frek + 1
		} else {
			frek = 1
		}
		if frek > maxFrek {
			maxFrek = frek
			hasil = A[i]
		}
	}
	return hasil
}

func main() {
	var A tabInt
	var n int
	bacaArray(&A, &n)
	insertionSort(&A, n)
	fmt.Println(modus(A, n))
}