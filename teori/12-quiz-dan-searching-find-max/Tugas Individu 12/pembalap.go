package main

import "fmt"

const NMAX = 100

type pembalap struct {
	nama string
	waktuLap float64
	topSpeed int
	pitStop int
	poin int
}

type tabPembalap [NMAX]pembalap

// Mengisi array A dengan n data pembalap (n maksimal NMAX)
func isiData(A *tabPembalap, n *int) {
	var i int
	fmt.Scan(n)
	if *n > NMAX {
		*n = NMAX
	}
	i = 0
	for i < *n {
		fmt.Scan(&A[i].nama, &A[i].waktuLap, &A[i].topSpeed, &A[i].pitStop, &A[i].poin)
		i = i + 1
	}
}

// Mengembalikan nama pembalap dengan top speed tertinggi dan terendah (n > 0)
func ekstrimSpeed(A tabPembalap, n int) (string, string) {
	var idxMax, idxMin, k int
	idxMax = 0
	idxMin = 0
	k = 1
	for k < n {
		if A[k].topSpeed > A[idxMax].topSpeed {
			idxMax = k
		}
		if A[k].topSpeed < A[idxMin].topSpeed {
			idxMin = k
		}
		k = k + 1
	}
	return A[idxMax].nama, A[idxMin].nama
}

// Mengembalikan seluruh data pembalap dengan waktu lap tercepat (n > 0)
func lapTercepat(A tabPembalap, n int) pembalap {
	var idxMin, k int
	idxMin = 0
	k = 1
	for k < n {
		if A[k].waktuLap < A[idxMin].waktuLap {
			idxMin = k
		}
		k = k + 1
	}
	return A[idxMin]
}

func main() {
	var data tabPembalap
	var n int
	var tertinggi, terendah string
	var p pembalap

	isiData(&data, &n)
	if n <= 0 {
		fmt.Println("Data kosong")
	} else {
		tertinggi, terendah = ekstrimSpeed(data, n)
		p = lapTercepat(data, n)
		fmt.Println(tertinggi)
		fmt.Println(terendah)
		fmt.Printf("%s %.2f %d %d %d\n", p.nama, p.waktuLap, p.topSpeed, p.pitStop, p.poin)
	}
}