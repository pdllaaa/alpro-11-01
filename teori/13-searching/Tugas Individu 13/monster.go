package main

import "fmt"

const NMAX = 100

type Monster struct {
	nama string
	hp, attack, defense, speed int
}

type tabMonster [NMAX]Monster

// Membaca n data monster (maksimal NMAX)
func isiData(A *tabMonster, n *int) {
	fmt.Scan(n)
	if *n > NMAX {
		*n = NMAX
	}
	for i := 0; i < *n; i++ {
		fmt.Scan(&A[i].nama, &A[i].hp, &A[i].attack, &A[i].defense, &A[i].speed)
	}
}

// a. Mengembalikan nama monster dengan HP tertinggi dan terendah (n >= 1)
func maxMinHP(A tabMonster, n int) (string, string) {
	idxMax, idxMin := 0, 0
	for i := 1; i < n; i++ {
		if A[i].hp > A[idxMax].hp {
			idxMax = i
		}
		if A[i].hp < A[idxMin].hp {
			idxMin = i
		}
	}
	return A[idxMax].nama, A[idxMin].nama
}

// Sequential search: indeks monster bernama x, atau -1
func cariIndeks(A tabMonster, n int, x string) int {
	for i := 0; i < n; i++ {
		if A[i].nama == x {
			return i
		}
	}
	return -1
}

// b. Mengembalikan data monster, atau pesan jika tidak ditemukan
func cariMonster(A tabMonster, n int, x string) string {
	idx := cariIndeks(A, n, x)
	if idx == -1 {
		return "Monster tidak ditemukan"
	}
	m := A[idx]
	return fmt.Sprintf("%s %d %d %d %d", m.nama, m.hp, m.attack, m.defense, m.speed)
}

func main() {
	var A tabMonster
	var n int
	var x string

	isiData(&A, &n)
	fmt.Scan(&x)

	if n <= 0 {
		fmt.Println("Monster tidak ditemukan")
		return
	}
	tertinggi, terendah := maxMinHP(A, n)
	fmt.Println(tertinggi)
	fmt.Println(terendah)
	fmt.Println(cariMonster(A, n, x))
}