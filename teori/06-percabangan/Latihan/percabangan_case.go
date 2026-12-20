package main

import "fmt"

func main() {
	lamp_status := "Kunings"

	if lamp_status == "Merah" {
		fmt.Println("Berhenti")
	} else if lamp_status == "Kuning" {
		fmt.Println("Hati-hati / Lebih Pelan")
	} else if lamp_status == "Hijau" {
		fmt.Println("Jalan")
	} else {
		fmt.Println("Perintah tidak terdaftar disini")
	}

	// x := 10
	// y := 10
	// fmt.Println(x == 10 || y == 10) //KONDISI FALSE

	// x == 10 -> False
	// y == 10 -> True
	// || / OR - False || True -> True
	// &&, ||, ! 

}