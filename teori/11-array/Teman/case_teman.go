package main

import "fmt"

type teman [100]string

func tulis(t *teman, n int) {
	for i := 0; i < n; i++ {
		fmt.Print("Masukkan nama teman ke-", i+1, ": ")
		fmt.Scanln(&t[i])
	}
}

func cetak(t *teman, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(t[i])
	}
}

func main() {
	var t teman // deklarasi array teman dengan tipe data string dan panjang 100
	var n int   // berapa banyak teman yang akan diinputkan
	fmt.Print("Masukkan jumlah teman: ")
	fmt.Scanln(&n)
	tulis(&t, n)
	cetak(&t, n)
}