# <h1 align="center">Laporan Praktikum Modul 14 - Searching dan Sorting Bahasa Pemrograman Go (Golang)  
</h1>
<p align="center">Fadila Riska Amalia Juniar - 109092600007</p>

## Dasar Teori

### A. Searching (Pencarian)
Searching adalah cara untuk menemukan data tertentu di dalam kumpulan data. Hasilnya bisa ditemukan, bisa juga tidak.

### B. Sequential Search
Mengecek data satu per satu dari awal sampai data ditemukan atau sampai data habis. Cara ini sederhana dan datanya tidak perlu urut.

#### C. Binary Search
Mencari dengan membagi data menjadi dua. Program mengecek data di tengah. Jika data tengah terlalu kecil, pencarian pindah ke kanan. Jika terlalu besar, pindah ke kiri. Syaratnya, data harus sudah urut berdasarkan hal yang dicari.

#### D. Sorting (Pengurutan)
Sorting adalah cara menyusun data agar berurutan, bisa dari kecil ke besar (ascending) atau dari besar ke kecil (descending).

#### E. Selection Sort
Mencari data terkecil atau terbesar dari sisa data, lalu menukarnya ke posisi yang seharusnya. Langkah ini diulang sampai semua data urut.

#### F. Insertion Sort
Mengambil data satu per satu, lalu menyisipkannya ke posisi yang tepat di antara data yang sudah urut. Data lain digeser untuk memberi tempat.

## Guided

### 1. [urutcari.go]

```go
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
```
#### Deskripsi
Program ini saya buat untuk mengurutkan bilangan dari yang terkecil memakai `Insertion Sort`. Setelah urut, saya mencari beberapa bilangan dengan `Binary Search`. Program menampilkan indeks bilangan yang ditemukan beserta jumlah langkah pencariannya. Kalau bilangannya tidak ada, program tetap menampilkan jumlah langkahnya.

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Output_minmax](/praktikum/14-sorting/guided/output%20urutcari.png)

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. [penonton.go]

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID, NomorKursi int
	Nama string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	var i, j, idx int
	var temp Penonton
	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idx].NomorKursi {
				idx = j
			}
		}
		temp = T[i]
		T[i] = T[idx]
		T[idx] = temp
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	var kiri, kanan, tengah, idx int
	kiri = 0
	kanan = n - 1
	idx = -1
	for kiri <= kanan && idx == -1 {
		tengah = (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			idx = tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return idx
}

func main() {
	var T arrPenonton
	var n, q, i, k, idx int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i = 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}

	fmt.Println("=== HASIL PENCARIAN ===")
	fmt.Scan(&q)
	for i = 0; i < q; i++ {
		fmt.Scan(&k)
		idx = cariKursi(T, n, k)
		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Output_penonton](/praktikum/14-sorting/unguided/output%20penonton.png)

#### Deskripsi
Program ini saya buat untuk mengelola data penonton konser. Data penonton saya urutkan berdasarkan nomor kursi memakai `Selection Sort`. Setelah itu, program memakai `Binary Search` untuk mengecek apakah suatu kursi sudah ditempati. Jika ada, nama penontonnya ditampilkan, dan jika tidak ada, kursinya dinyatakan kosong.

## Kesimpulan
Dari praktikum ini, saya jadi paham bahwa sorting dan searching saling berhubungan. Data yang sudah urut bisa dicari lebih cepat dengan Binary Search karena tidak perlu dicek satu per satu. Untuk mengurutkannya, saya memakai Insertion Sort pada bilangan dan Selection Sort pada data penonton. Keduanya mudah diterapkan di Go, baik untuk data biasa maupun data struct.

## Referensi
1. Fakultas Informatika, Universitas Telkom. Modul Algoritma Pemrograman: Bab 7 Pencarian dan Pengurutan (Modul 13 dan 14).
2. The Go Authors. The Go Programming Language Specification. https://go.dev/ref/spec
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->