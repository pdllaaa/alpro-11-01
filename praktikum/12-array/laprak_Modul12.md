# <h1 align="center">Laporan Praktikum Modul 12 - Array Bahasa Pemrograman Go (Golang)  
</h1>
<p align="center">Fadila Riska Amalia Juniar - 109092600007</p>

## Dasar Teori

### A. Pengertian Array
`Array` adalah kumpulan elemen bertipe sama yang disimpan berurutan di dalam satu variabel, dan setiap elemennya diakses lewat nomor indeks. Di Go, array berukuran tetap (statis), jadi jumlah elemennya harus ditentukan saat deklarasi dan tidak berubah selama program berjalan. Indeks array dimulai dari 0 sampai `len(A)-1`.

### B. Deklarasi Array
Array dideklarasikan dengan bentuk [N]Tipe. Agar mudah dipakai ulang, ukuran biasanya ditulis sebagai konstanta dan tipe arraynya diberi nama sendiri:
```go
const NMAX int = 9999
type arrReal [NMAX]float64

var A arrReal
```
Fungsi len(A) mengembalikan kapasitas array, bukan jumlah data yang terisi. Karena itu jumlah data yang benar-benar dipakai disimpan terpisah di variabel n, dan data yang valid berada di A[0..n-1].

#### C. Mengakses Elemen dan Array of Struct
Elemen array diakses dengan A[i]. Kalau elemennya berupa struct, field-nya diakses dengan tanda titik, misalnya T[i].borrowed. Perlu diingat bahwa posisi data biasanya dihitung mulai dari 1, sedangkan indeks array mulai dari 0, sehingga posisi = indeks + 1.

#### D. Array sebagai Parameter
Array yang dikirim ke subprogram akan disalin (pass by value), sehingga perubahan di dalam subprogram tidak sampai ke pemanggil. Kalau isi array perlu berubah, seperti pada bacaData, balikData, dan hapusBuku, array dikirim sebagai pointer (*) dan dipanggil dengan tanda &:
```go
func balikData(A *arrReal, n int) { ... A[i] = ... }
// pemanggilan: balikData(&data, n)
```
Kalau array hanya dibaca, seperti pada cetakData dan rataRata, cukup dikirim by value.

#### E. Operasi Dasar pada Array
- Menjumlah dan rata-rata: elemen ditelusuri satu per satu, lalu total dibagi float64(n). Konversi eksplisit dibutuhkan karena Go menerapkan strict typing.
- Mencari nilai terbesar dan terkecil: yang disimpan adalah indeksnya, bukan nilainya. Dengan pembandingan > dan < (bukan >= dan <=), kalau ada nilai sama maka indeks pertama yang dipertahankan.
- Membalik array: elemen depan ditukar dengan elemen belakang sebanyak n/2 kali memakai satu variabel sementara, tanpa array bantuan.
- Menghapus elemen: elemen setelahnya digeser ke kiri, lalu n dikurangi 1.
- Menyisipkan elemen: elemen digeser ke kanan mulai dari yang paling belakang supaya tidak saling menimpa, lalu n ditambah 1.

## Guided

### 1. [curah.go]

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}
```
#### Deskripsi
Pada program `curah.go`, saya membuat program untuk mengolah data curah hujan bulanan yang disimpan dalam array. Program membaca `n data`, lalu menampilkan `data awal`, `nilai tertinggi` dan `terendah beserta posisinya`, `rata-rata`, dan `data setelah dibalik`. Ada lima subprogram: `bacaData` untuk membaca data, `cetakData` untuk menampilkan data, `cariMaksMin` untuk mencari indeks nilai terbesar dan terkecil, `rataRata` untuk menghitung rata-rata, dan `balikData` untuk membalik urutan.

Array dikirim sebagai pointer pada bacaData dan balikData karena isinya berubah, sedangkan cetakData, cariMaksMin, dan rataRata cukup pass by value. Pada cariMaksMin saya memakai > dan < supaya kalau ada nilai yang sama, indeks pertama yang dipakai. balikData menukar elemen depan dengan elemen belakang sebanyak n/2 kali, jadi tidak perlu array bantuan. Posisi yang ditampilkan adalah indeks+1 karena posisi dimulai dari 1.

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Output_curah](/praktikum/12-array/guided/output%20curah.png)

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. [perpustakaan.go]

```go
package main

import "fmt"

const NMAX int = 100

type book struct {
	code, title string
	borrowed    int
	pages       int
}

type books [NMAX]book

// Membaca data buku sampai kode "SELESAI"
func bacaData(T *books, n *int) {
	var kode string
	*n = 0
	fmt.Scan(&kode)
	for kode != "SELESAI" && *n < NMAX {
		T[*n].code = kode
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n = *n + 1
		fmt.Scan(&kode)
	}
}

func cetakData(T books, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

// IS : T[0..n-1] dan x terdefinisi
// FS : semua buku dengan borrowed < x terhapus dengan cara menggeser
//      elemen setelahnya ke kiri; urutan buku tersisa tetap; n berkurang
func hapusBuku(T *books, n *int, x int) {
	var i, j int
	i = 0
	for i < *n {
		if T[i].borrowed < x {
			for j = i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n = *n - 1
			// tidak menaikkan i: elemen yang baru bergeser ke i perlu dicek lagi
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	var i, total int
	for i = 0; i < n; i++ {
		total = total + T[i].borrowed
	}
	return total
}

// Indeks buku dengan peminjaman tertinggi;
// jika sama, pilih yang halamannya lebih sedikit
func idxFavorit(T books, n int) int {
	var i, idx int
	idx = 0
	for i = 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed ||
			(T[i].borrowed == T[idx].borrowed && T[i].pages < T[idx].pages) {
			idx = i
		}
	}
	return idx
}

func main() {
	var T books
	var n, x int

	bacaData(&T, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(T, n)

	hapusBuku(&T, &n, x)
	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}
	cetakData(T, n)

	fmt.Printf("Total peminjaman: %d\n", totalPinjam(T, n))
	fmt.Println("Buku paling sering dipinjam:")
	fav := idxFavorit(T, n)
	fmt.Printf("%s %s %d %d\n", T[fav].code, T[fav].title, T[fav].borrowed, T[fav].pages)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Output_perpustakaan](/praktikum/12-array/unguided/output%20perpustakaan.png)

#### Deskripsi
Pada program `perpustakaan.go`, saya membuat program untuk `merapikan data buku` seperti `menghapus buku` yang jumlah peminjamannya kurang dari X, lalu `menampilkan total peminjaman` dan `buku paling sering dipinjam` dari data yang tersisa. Data `setiap buku disimpan` dalam `struct book`, dan `semua buku disimpan` dalam `array books`. Data dibaca sampai kode `SELESAI`, lalu dilanjutkan membaca nilai X.

Prosedur hapusBuku menghapus buku dengan cara menggeser elemen setelahnya ke kiri. Indeks tidak dinaikkan setelah menghapus karena elemen yang baru bergeser ke posisi itu belum diperiksa. Fungsi totalPinjam menjumlahkan peminjaman semua buku yang tersisa, dan fungsi idxFavorit mencari buku dengan peminjaman terbanyak, dan kalau sama, dipilih yang halamannya lebih sedikit. Kalau semua buku terhapus, program menampilkan Tidak ada buku tersisa lalu berhenti.

## Kesimpulan
Setelah melakukan praktikum Modul 12, saya memahami bahwa array di Go berukuran tetap dan indeksnya dimulai dari 0, sehingga jumlah data yang terpakai perlu disimpan terpisah di variabel n. Saya juga memahami bahwa array yang dikirim ke subprogram disalin (pass by value), jadi kalau isinya harus berubah, seperti pada bacaData, balikData, dan hapusBuku, array dikirim sebagai pointer (* pada deklarasi dan & saat pemanggilan).

Dari soal `curah.go`, saya belajar mencari nilai terbesar dan terkecil lewat indeks, serta membalik array tanpa array bantuan dengan menukar elemen depan dan belakang. Dari soal `perpustakaan.go`, saya belajar memakai array berisi struct dan menghapus elemen dengan menggeser elemen ke kiri, dengan memperhatikan bahwa elemen yang baru bergeser tetap harus diperiksa lagi.

## Referensi
1. Universitas Telkom. (t.t.). Soal Tugas Praktikum Modul 12: Algoritma dan Pemrograman 2 — Array Bahasa Pemrograman Go (Golang). Laboratorium Praktikum Informatika, Fakultas Informatika, Universitas Telkom.
2. Universitas Telkom. (t.t.). Modul 11 - Tipe Bentukan dan Array (Go). Modul Algoritma Pemrograman, Fakultas Informatika, Universitas Telkom.
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->