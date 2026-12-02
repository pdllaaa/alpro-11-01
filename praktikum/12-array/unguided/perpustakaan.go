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