package main

import "fmt"

func GanjilGenap (number int) string {
	if number%2 == 0 {
		return "Genap"
	} else {
		return "Ganjil"
	}
	
	
}

func main() {
	Hasil := GanjilGenap(20)
	fmt.Println(Hasil)
}
