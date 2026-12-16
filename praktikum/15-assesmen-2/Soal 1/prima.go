package main

import "fmt"

const NMAX = 100

type tabInt [NMAX]int

func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func sort(arr *tabInt, n int) {
	var i, j, idxMin, temp int
	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if arr[j] < arr[idxMin] {
				idxMin = j
			}
		}
		temp = arr[i]
		arr[i] = arr[idxMin]
		arr[idxMin] = temp
	}
}

func searchPrime(arr tabInt, n int) {
	var i, count int
	count = 0

	for i = 0; i < n; i++ {
		if isPrime(arr[i]) {
			if count > 0 {
				fmt.Print(" ")
			}
			fmt.Print(arr[i])
			count++
		}
	}
	if count == 0 {
		fmt.Print("tidak ada bilangan prima di array tersebut")
	} else {
		fmt.Println()
		fmt.Println("jumlah prima: ", count)
	}
}

func main() {
	var arr tabInt
	var n, i int

	fmt.Scan(&n)

	for i = 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}
	sort(&arr, n)
	searchPrime(arr, n)
}