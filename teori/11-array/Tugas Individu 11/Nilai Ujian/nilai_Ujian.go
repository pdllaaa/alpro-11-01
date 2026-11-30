package main

import "fmt"

type tabNilai [100]int

// I.S. data nilai suatu kelas siap pada piranti masukan (berakhir bilangan negatif)
// F.S. t berisi n data nilai suatu kelas
func inputData(t *tabNilai, n *int) {
	var x int
	*n = 0
	fmt.Scan(&x)
	for x >= 0 && *n < 100 {
		t[*n] = x
		*n++
		fmt.Scan(&x)
	}
}

// tertinggi mengembalikan nilai terbesar dari n data (n >= 1)
func tertinggi(t tabNilai, n int) int {
	var i int
	maks := t[0]
	for i = 1; i < n; i++ {
		if t[i] > maks {
			maks = t[i]
		}
	}
	return maks
}

func main() {
	var kelasA, kelasB tabNilai
	var nA, nB int

	inputData(&kelasA, &nA)
	inputData(&kelasB, &nB)
	fmt.Println(tertinggi(kelasA, nA))
	fmt.Println(tertinggi(kelasB, nB))
}