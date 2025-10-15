package main

import (
	"fmt"
)

func main() {

	//deklarasi variabel
	var jumlah_perjalanan, jarak_tempuh, kecepatan_kapal, penggunaan_bahan_bakar, bahan_bakar_tersedia, bahan_bakar_dibutuhkan int

	//input jumlah perjalanan
	fmt.Print("Masukkan jumlah perjalanan")
	fmt.Scan(&jumlah_perjalanan)

	//loop untuk setiap perjalanan
	for i := 1; i <= jumlah_perjalanan; i++ {
		fmt.Print("Masukkan jarak tempuh (km)")
		fmt.Scan(&jarak_tempuh)

		fmt.Print("Masukkan kecepatan kapal (km/jam)")
		fmt.Scan(&kecepatan_kapal)

		fmt.Print("Masukkan penggunaan bahan bakar (liter/km)")
		fmt.Scan(&penggunaan_bahan_bakar)

		fmt.Print("Masukkan jumlah bahan bakar yang tersedia (liter)")
		fmt.Scan(&bahan_bakar_tersedia)

		//perhitungan konsumsi bahan bakar
		bahan_bakar_dibutuhkan = jarak_tempuh * penggunaan_bahan_bakar

		//menentukan apakah perjalanan dapat dilakukan
		if bahan_bakar_tersedia >= bahan_bakar_dibutuhkan {
			fmt.Println("Perjalanan dapat dilakukan")
		} else {
			fmt.Println("Perjalanan tidak dapat dilakukan")
		}
	}
}
