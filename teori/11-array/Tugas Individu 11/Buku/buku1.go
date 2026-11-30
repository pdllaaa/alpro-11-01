package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const MAKS = 500

type buku struct {
	kode, judul, penerbit string
	tahun                 int
}

type tabBuku [MAKS]buku

var sc = bufio.NewScanner(os.Stdin)

// I.S. terdefinisi T berisi N buku
// F.S. T bertambah 1 buku; tampilkan "data penuh" jika sudah penuh.
// Format satu baris: <kode> <judul (boleh banyak kata)> <penerbit> <tahun>
func tambahBuku(T *tabBuku, N *int) {
	if *N == MAKS {
		fmt.Println("data penuh")
		return
	}
	if !sc.Scan() {
		return
	}
	f := strings.Fields(sc.Text())
	if len(f) < 4 {
		fmt.Println("format salah, minimal: kode judul penerbit tahun")
		return
	}
	tahun, _ := strconv.Atoi(f[len(f)-1])
	T[*N].kode = f[0]
	T[*N].judul = strings.Join(f[1:len(f)-2], " ")
	T[*N].penerbit = f[len(f)-2]
	T[*N].tahun = tahun
	*N++
}

// I.S. terdefinisi T berisi N buku dan string X
// F.S. menampilkan data buku yang diterbitkan oleh penerbit X
func cetak(T tabBuku, N int, X string) {
	var i int
	for i = 0; i < N; i++ {
		if T[i].penerbit == X {
			fmt.Printf("Kode: %s, Judul: %s, Penerbit: %s, Tahun: %d\n",
				T[i].kode, T[i].judul, T[i].penerbit, T[i].tahun)
		}
	}
}

func main() {
	var T tabBuku
	var N, i int
	var X string

	for i = 1; i <= 10; i++ {
		tambahBuku(&T, &N)
	}
	if sc.Scan() {
		X = strings.TrimSpace(sc.Text())
	}
	cetak(T, N, X)
}