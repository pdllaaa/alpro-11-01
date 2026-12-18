# <h1 align="center">Tugas Pendahuluan Modul 14 - "Searching dan Sorting" Bahasa Pemrograman Go (Golang)<h1>
<p align="center">Fadila Riska Amalia Juniar - 109092600007</p>

 ### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && (puluhan(A[j]) > puluhan(temp) ||
			(puluhan(A[j]) == puluhan(temp) && A[j] > temp)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	var i int
	var ketemu bool = false
	fmt.Print("Bilangan dengan digit puluhan ", d, ":")
	for i = 0; i < n; i++ {
		if puluhan(A[i]) == d {
			fmt.Print(" ", A[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Print(" tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d, i int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting:")
	for i = 0; i < n; i++ {
		fmt.Print(" ", A[i])
	}
	fmt.Println()
	cariPuluhan(A, n, d)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output digitpuluhan](/praktikum/14-sorting/tp/digit%20puluhan/output%20digitpuluhan.png)

#### Deskripsi
Program ini saya buat untuk mengurutkan bilangan berdasarkan digit puluhannya. Kalau digit puluhannya sama, yang nilainya lebih kecil ditaruh di depan. Pengurutannya memakai `Insertion Sort`, yaitu mengambil data satu per satu lalu menyisipkannya ke posisi yang tepat. Setelah terurut, saya memakai `Sequential Search` untuk mengecek semua data dari awal sampai akhir, lalu mencetak bilangan yang digit puluhannya sesuai dengan yang dicari. Kalau tidak ada, program akan menampilkan `"tidak ada"`.

### 2. lomba.go

```go
package main

import "fmt"

const NMAX = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func selectionSortPeserta(T *TabPeserta, n int) {
	var i, j, idx int
	var temp Peserta
	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if T[j].nilai > T[idx].nilai ||
				(T[j].nilai == T[idx].nilai && T[j].durasi < T[idx].durasi) {
				idx = j
			}
		}
		temp = T[i]
		T[i] = T[idx]
		T[idx] = temp
	}
}

func cariID(T TabPeserta, n int, id string) int {
	var i int = 0
	var idx int = -1
	for i < n && idx == -1 {
		if T[i].id == id {
			idx = i
		}
		i++
	}
	return idx
}

func main() {
	var T TabPeserta
	var n, i, idx int
	var id string

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&id)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i = 0; i < n; i++ {
		fmt.Println(T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx = cariID(T, n, id)
	if idx != -1 {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", id, T[idx].nama, idx+1)
	} else {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", id)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output lomba](/praktikum/14-sorting/tp/lomba/output%20lomba.png)

#### Deskripsi
Program ini saya buat untuk mengurutkan data peserta lomba dan mencari peringkat salah satu peserta. Peserta diurutkan dari nilai tertinggi ke terendah memakai `Selection Sort`. Kalau ada nilai yang sama, peserta yang mengerjakan lebih cepat berada di atas. Setelah itu, program mencari ID peserta satu per satu dengan `Sequential Search`. Kalau ID-nya ketemu, program menampilkan nama dan peringkatnya, sedangkan kalau tidak ada akan muncul pesan tidak ditemukan.

#### Kesimpulan
Dari kedua program ini, saya jadi lebih paham cara mengurutkan dan mencari data di Go. Insertion Sort saya pakai untuk mengurutkan bilangan berdasarkan digit puluhannya, sedangkan Selection Sort untuk mengurutkan peserta berdasarkan nilai dan durasi. Ternyata aturan pengurutan bisa disesuaikan dengan kebutuhan, cukup dengan mengubah kondisi perbandingannya. Untuk pencarian, saya memakai Sequential Search yang mengecek data satu per satu. Caranya sederhana dan tetap bisa dipakai walaupun data yang dicari, seperti ID atau digit puluhan, tidak menjadi urutan utama.