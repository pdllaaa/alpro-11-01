package main

import "fmt"

const KAPASITAS = 128

type larik [KAPASITAS]int

// I.S. terdefinisi n (n <= 128)
// F.S. A berisi n bilangan dari masukan
func isiArray(A *larik, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// I.S. terdefinisi A berisi n bilangan
// F.S. isi A terbalik urutannya
func balik(A *larik, n int) {
	var i, temp int
	for i = 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

// I.S. terdefinisi A berisi n bilangan
// F.S. isi A ditampilkan dalam satu baris
func cetak(A larik, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()
}

// zigzag mengembalikan true jika A berpola naik-turun atau turun-naik
func zigzag(A larik, n int) bool {
	if n <= 1 {
		return true
	}
	ok := true
	naik := A[1] > A[0]
	i := 1
	for ok && i <= n-1 {
		if naik {
			ok = A[i] > A[i-1]
		} else {
			ok = A[i] < A[i-1]
		}
		naik = !naik
		i++
	}
	return ok
}

func main() {
	var A larik
	var n int

	fmt.Scan(&n)
	isiArray(&A, n)

	fmt.Print("Isi array     : ")
	cetak(A, n)
	fmt.Println("Zigzag?       :", zigzag(A, n))

	balik(&A, n)
	fmt.Print("Setelah dibalik: ")
	cetak(A, n)
	fmt.Println("Zigzag?       :", zigzag(A, n))
}