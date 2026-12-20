package main

import "fmt"

func add(a, b int32) int32 { // fungsi punya keyword tipe data kembali dan return
	return a + b
}

func eating() { // procedur punya keyword void dan tidak return
	fmt.Println("Saya lapar")
	fmt.Println("Saya ngambil piring")
	fmt.Println("saya ngambil nasi dan beberapa lauk")
	fmt.Println("Saya makan nasi dan lauk")
}

func hitungF(x, y int) {
	var hasil int
	hasil = 2*x + y - 5
	fmt.Println(hasil)
} // prosedur

func hitungFF(x, y int) int {
	var hasil int
	hasil = 2*x + y - 5
	return hasil
} // fungsi

func main() {
	fmt.Println(hitungFF(2, 3))
	x := 2
	y := 3
	hitungF(2, 3)          // cara panggil prosedur semua argumen adalah nilai
	hitungF(x, y)          // cara panggil prosedur semua argumen adalah variabel
	hitungF(x, 3)          // cara panggil prosedur semua argumen adalah campuran
	fmt.Println(add(2, 3)) // cara panggil fungsi
	eating()               // cara panggil prosedur
	// fmt.Println(eating())  // cara panggil prosedur dengan return
}