package main

import "fmt"

const NMAX = 100

type mahasiswa struct {
	nama string
	uts int
	uas int
	tugas int
	akhir float64
}

type tabMhs [NMAX]mahasiswa

func nilaiAkhir(u, a, g int) float64 {
	return float64(3*u+4*a+3*g) / 10
}

func bacaData(A *tabMhs, N *int) {
	var i int
	fmt.Scan(N)
	for i = 0; i < *N; i++ {
		fmt.Scan(&A[i].nama, &A[i].uts, &A[i].uas, &A[i].tugas)
		A[i].akhir = nilaiAkhir(A[i].uts, A[i].uas, A[i].tugas)
	}
}

func insertionSort(A *tabMhs, N int) {
	var pass, i int
	var temp mahasiswa
	pass = 1
	for pass <= N-1 {
		i = pass
		temp = A[pass]
		for i > 0 && (temp.akhir > A[i-1].akhir ||
			(temp.akhir == A[i-1].akhir && temp.nama < A[i-1].nama)) {
			A[i] = A[i-1]
			i = i - 1
		}
		A[i] = temp
		pass = pass + 1
	}
}

func tampilData(A tabMhs, N int) {
	var i int
	for i = 0; i < N; i++ {
		fmt.Println(A[i].nama, A[i].akhir)
	}
}

func main() {
	var A tabMhs
	var n int
	bacaData(&A, &n)
	insertionSort(&A, n)
	tampilData(A, n)
}