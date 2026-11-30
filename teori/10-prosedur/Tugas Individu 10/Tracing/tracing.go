package main

import "fmt"

// a) in p, q
func procXa(p, q int) {
	p = p * 2
	q = p + q
}

// b) in p, in/out q
func procXb(p int, q *int) {
	p = p * 2
	*q = p + *q
}

// c) in/out p, in q
func procXc(p *int, q int) {
	*p = *p * 2
	q = *p + q
}

// d) in/out p, q
func procXd(p, q *int) {
	*p = *p * 2
	*q = *p + *q
}

func main() {
	var m int

	m = 5
	procXa(m, m)
	fmt.Println("a) ", m) // 5

	m = 5
	procXb(m, &m)
	fmt.Println("b) ", m) // 15

	m = 5
	procXc(&m, m)
	fmt.Println("c) ", m) // 10

	m = 5
	procXd(&m, &m)
	fmt.Println("d) ", m) // 20
}