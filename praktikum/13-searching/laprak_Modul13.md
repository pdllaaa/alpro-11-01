# <h1 align="center">Laporan Praktikum Modul 13 - Find Min Max Bahasa Pemrograman Go (Golang)  
</h1>
<p align="center">Fadila Riska Amalia Juniar - 109092600007</p>

## Dasar Teori

### A. Pengertian Nilai Esktrem
Pencarian nilai ekstrim adalah cara mencari nilai paling kecil (minimum) atau paling besar (maksimum) dalam sekumpulan data. Data diperiksa satu per satu secara berurutan:
1. Elemen pertama dianggap sebagai nilai ekstrim sementara.
2. Elemen kedua sampai terakhir dibandingkan dengan nilai sementara itu. Kalau ada yang lebih kecil atau lebih besar, nilai sementara diganti.
3. Setelah semua diperiksa, nilai yang tersimpan adalah hasilnya.

### B. Nilai Ekstrim pada Array of Struct
Pada data bertipe struct, yang dibandingkan adalah salah satu field-nya, misalnya IPK atau nomor kursi. Dengan menyimpan indeksnya, data lain milik orang tersebut tetap bisa diakses, seperti `T[idx].Nama` atau `T[idx].ID`.

#### C. Terkecil Kedua dan Terbesar Kedua
Terkecil kedua adalah nilai terkecil di antara data yang lebih besar dari minimum. Terbesar kedua adalah nilai terbesar di antara data yang lebih kecil dari maksimum. Kalau semua data sama, keduanya tidak ada.

## Guided

### 1. [minmax.go]

```go
package main 

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) { 
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) { 
	fmt.Println("Data:")
	for i := 0; i < n; i++ { 
		if i > 0 { 
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println() 
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i 
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min { 
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```
#### Deskripsi
Pada program `minmax.go`, saya membuat program untuk mencari nilai terkecil dan terbesar dari sekumpulan bilangan bulat. Pertama, program membaca jumlah data `n`, lalu membaca datanya dan menampilkannya kembali. Setelah itu, `idxMin` dan `idxMax` mencari indeks nilai terkecil dan terbesar, dengan indeks dimulai dari 0.

Saya juga mencari nilai terkecil kedua dan terbesar kedua. `keduaTerkecil` mencari nilai paling kecil di antara data yang lebih besar dari nilai minimum, sedangkan `keduaTerbesar` melakukan kebalikannya. Jika semua data bernilai sama, program menampilkan "tidak ada".

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Output_minmax](/praktikum/13-searching/guided/ouput%20minmax.png)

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

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 1 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	if n < 1 || n > NMAX {
		return
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	idxG := idxGanjilMin(T, n)
	idxE := idxGenapMax(T, n)

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if idxG != -1 {
		cetakPenonton(T[idxG])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if idxE != -1 {
		cetakPenonton(T[idxE])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Output_penonton](/praktikum/13-searching/unguided/output%20penonton.png)

#### Deskripsi
Pada program `penonton.go`, saya membuat program untuk mengolah data penonton yang berisi ID, nama, dan nomor kursi. Semua data disimpan dalam array of struct dengan kapasitas 100.

Program kemudian mencari dua penonton, yaitu yang nomor kursinya ganjil paling kecil (`idxGanjilMin`) dan yang nomor kursinya genap paling besar (`idxGenapMax`). Jika tidak ada kursi ganjil atau genap, fungsinya mengembalikan `-1` dan program menampilkan pesan bahwa penontonnya tidak ada.

## Kesimpulan
Dari praktikum Modul 13, saya memahami bahwa nilai ekstrim dicari dengan memeriksa data satu per satu sambil menyimpan indeks nilai terkecil atau terbesar sementara. Lewat `minmax.go`, saya juga belajar mencari nilai kedua terkecil dan kedua terbesar. Lewat `penonton.go`, saya belajar mencari nilai ekstrim pada array of struct dengan syarat tertentu.

## Referensi
1. Universitas Telkom. (t.t.). *Modul 12: Pencarian Nilai Ekstrim – Pemrograman Go*. Modul Algoritma dan Pemrograman, Fakultas Informatika, Universitas Telkom.
2. Universitas Telkom. (2026). *Soal Tugas Praktikum Modul 13: Algoritma dan Pemrograman 2 – Find Min Max, Bahasa Pemrograman Go (Golang)*. Laboratorium Praktikum Informatika, Fakultas Informatika, Universitas Telkom.
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->