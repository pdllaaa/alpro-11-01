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