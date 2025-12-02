package main

import "fmt"


func main() {
	var nama string
	fmt.Printf("Masukan nama:")
	fmt.Scan(&nama)

	var namaBarang string
	fmt.Printf("Masukan nama barang:")
	fmt.Scan(&namaBarang)

	var jumlah int
	fmt.Printf("Masukan jumlah:")
	fmt.Scan(&jumlah)

	var harga int
	fmt.Printf("Masukan harga:")
	fmt.Scan(&harga)

	
	var Total int
	Total = jumlah * harga

	fmt.Println("Masukan nama:", nama)
	fmt.Println("Masukan namaBarang:", namaBarang)
	fmt.Println("Masukan jumlah:", jumlah)
	fmt.Println("Masukan harga:", harga)
	fmt.Println("Total:", Total)
	


	/*
	1.minta input nama pelanggan
	2.minta input jumlah barang & harga per barang
	3.hitung total harga barang
	4.format tampilannya sprintf atau printf, format kasih rapi
	*/
}
