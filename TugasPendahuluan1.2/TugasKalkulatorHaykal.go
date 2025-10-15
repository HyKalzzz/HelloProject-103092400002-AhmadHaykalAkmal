package main

import "fmt"

func menu() {
	fmt.Println("-----------------------")
	fmt.Println("        M E N U       ")
	fmt.Println("-----------------------")
	fmt.Println("1. Hitung Penjumlahan")
	fmt.Println("2. Hitung Perkalian")
	fmt.Println("3. Hitung Pembagian")
	fmt.Println("4. Exit")
	fmt.Println("-----------------------")
}

func hitungJumlah() {
	var x, y int
	fmt.Print("Masukkan dua bilangan yang akan dijumlahkan: ")
	fmt.Scan(&x, &y)
	fmt.Println("Hasil penjumlahan:", x+y)
}

func hitungKali() {
	var x, y int
	fmt.Print("Masukkan dua bilangan yang akan dikalikan: ")
	fmt.Scan(&x, &y)
	fmt.Println("Hasil perkalian:", x*y)
}

func hitungBagi() {
	var x, y float64
	fmt.Print("Masukkan dua bilangan yang akan dibagi: ")
	fmt.Scan(&x, &y)
	if y != 0 {
		fmt.Println("Hasil pembagian:", x/y)
	} else {
		fmt.Println("Error: Pembagian dengan nol tidak diperbolehkan.")
	}
}

func main() {
	var pilih int

	pilih = 0

	for pilih != 4 {
		menu()
		fmt.Print("Pilih (1/2/3/4)? ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			hitungJumlah()
		} else if pilih == 2 {
			hitungKali()
		} else if pilih == 3 {
			hitungBagi()
		}
	}
}
