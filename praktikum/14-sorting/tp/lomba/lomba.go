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