# <h1 align="center">Tugas Pendahuluan Modul 13 - "Find Min Max" Bahasa Pemrograman Go (Golang)</h1>
<p align="center">Fadila Riska Amalia Juniar - 109092600007</p>

 ### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

// mengembalikan digit puluhan dari x
func puluhan(x int) int {
	return (x / 10) % 10
}

// mengembalikan indeks bilangan dengan digit puluhan terbesar.
// jika digit puluhan sama, pilih bilangan yang nilainya paling besar.
func idxPuluhanMax(A arrInt, n int) int {
	var idx int = 0
	var j int = 1
	for j < n {
		if puluhan(A[j]) > puluhan(A[idx]) {
			idx = j
		} else if puluhan(A[j]) == puluhan(A[idx]) && A[j] > A[idx] {
			idx = j
		}
		j = j + 1
	}
	return idx
}

// mengembalikan indeks bilangan dengan digit puluhan terkecil.
// jika digit puluhan sama, pilih bilangan yang nilainya paling kecil.
func idxPuluhanMin(A arrInt, n int) int {
	var idx int = 0
	var j int = 1
	for j < n {
		if puluhan(A[j]) < puluhan(A[idx]) {
			idx = j
		} else if puluhan(A[j]) == puluhan(A[idx]) && A[j] < A[idx] {
			idx = j
		}
		j = j + 1
	}
	return idx
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	var iMax int = idxPuluhanMax(A, n)
	var iMin int = idxPuluhanMin(A, n)

	fmt.Println("Digit puluhan terbesar:", A[iMax])
	fmt.Println("Digit puluhan terkecil:", A[iMin])
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output digitPuluhan](/praktikum/13-searching/tp/Digit%20Puluhan/output%20digitpuluhan.png)

#### Deskripsi
Program `digitpuluhan.go` dipakai untuk mencari bilangan dengan digit puluhan terbesar dan terkecil dari sekumpulan bilangan bulat positif. Fungsi `puluhan` mengambil digit kedua dari kanan dengan rumus `(x / 10) % 10`. Fungsi `idxPuluhanMax` dan `idxPuluhanMin` menelusuri array dari indeks 1 sambil menyimpan indeks kandidat terbaik. Kalau digit puluhan sama, bilangan yang nilainya lebih besar (untuk max) atau lebih kecil (untuk min) yang dipilih. Di akhir, program menampilkan bilangan dengan digit puluhan terbesar dan terkecil.

Program ini bagian dari `Tugas Pendahuluan`. Dari program ini saya belajar bahwa pencarian nilai ekstrim tidak selalu membandingkan nilai aslinya, tetapi bisa membandingkan bagian tertentu dari nilai itu, dengan aturan tambahan kalau ada yang sama.

### 2. lomba.go

```go
package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

// indeks peserta terbaik: nilai tertinggi, jika sama pilih durasi tercepat
func idxTerbaik(T TabPeserta, n int) int {
	var idx int = 0
	var j int = 1
	for j < n {
		if T[j].nilai > T[idx].nilai {
			idx = j
		} else if T[j].nilai == T[idx].nilai && T[j].durasi < T[idx].durasi {
			idx = j
		}
		j = j + 1
	}
	return idx
}

// indeks peserta dengan nilai terendah: jika sama pilih durasi terlama
func idxTerendah(T TabPeserta, n int) int {
	var idx int = 0
	var j int = 1
	for j < n {
		if T[j].nilai < T[idx].nilai {
			idx = j
		} else if T[j].nilai == T[idx].nilai && T[j].durasi > T[idx].durasi {
			idx = j
		}
		j = j + 1
	}
	return idx
}

// jumlah peserta dengan nilai di atas rata-rata seluruh peserta
func diAtasRata(T TabPeserta, n int) int {
	var total int = 0
	var j int = 0
	for j < n {
		total = total + T[j].nilai
		j = j + 1
	}
	var rata float64 = float64(total) / float64(n)

	var jumlah int = 0
	j = 0
	for j < n {
		if float64(T[j].nilai) > rata {
			jumlah = jumlah + 1
		}
		j = j + 1
	}
	return jumlah
}

func main() {
	var T TabPeserta
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	var b int = idxTerbaik(T, n)
	var r int = idxTerendah(T, n)

	fmt.Println("Peserta terbaik:", T[b].id, T[b].nama, T[b].nilai, T[b].durasi)
	fmt.Println("Peserta dengan nilai terendah:", T[r].id, T[r].nama, T[r].nilai, T[r].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", diAtasRata(T, n))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output lomba](/praktikum/13-searching/tp/Lomba/output%20lomba.png)

#### Deskripsi
Program `lomba.go` dipakai untuk mengelola data peserta lomba coding. Setiap peserta menyimpan ID, nama, nilai, dan durasi dalam `struct`. Fungsi `idxTerbaik` mencari peserta dengan nilai tertinggi, dan kalau nilainya sama dipilih durasi tercepat. Fungsi `idxTerendah` mencari nilai terendah, dan kalau sama dipilih durasi terlama. Fungsi `diAtasRata` menghitung berapa peserta yang nilainya di atas rata-rata. Di akhir, program menampilkan data peserta terbaik, data peserta dengan nilai terendah, dan jumlah peserta di atas rata-rata.

Program ini bagian dari `Tugas Pendahuluan`. Dari program ini saya belajar bahwa fungsi lebih baik mengembalikan indeks daripada nilainya, karena dari indeks saya bisa mengakses semua data peserta tanpa perlu mengurutkan array.

#### Kesimpulan
Dari praktikum ini, saya belajar cara mencari nilai terbesar dan terkecil di array dengan menyimpan satu kandidat lalu membandingkannya dengan elemen lain satu per satu. Kalau yang dikembalikan adalah indeks, bukan nilainya, kita tetap bisa mengakses seluruh data, terutama pada array `struct`. Saya juga belajar menangani kasus nilai yang sama dengan menambahkan syarat pembanding kedua, misalnya nilai bilangan atau durasi pengerjaan. Selain itu, perhitungan rata-rata butuh konversi ke `float64` supaya hasilnya tidak terpotong.