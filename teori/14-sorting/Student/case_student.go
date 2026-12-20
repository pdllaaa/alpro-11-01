package main

const nMAX int = 1000

type student struct {
	name, sid string
	gpa       float64
}

type tabMhs [nMAX]student

func urutkanIPK(T *tabMhs, n int) {
	var pass, idx, i int
	var temp student

	pass = 1
	for pass <= n-1 {
		idx = pass - 1
		i = pass
		for i < n {
			if T[idx].gpa < T[i].gpa {
				idx = 1
			}
			i++
		}
		temp = T[pass-1]
		T[pass-1] = T[idx]
		T[idx] = temp
		pass++
	}
}