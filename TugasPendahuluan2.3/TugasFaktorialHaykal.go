package main

import "fmt"

func bilanganFaktorial(n int) int {
	if n == 1 {
		return 1
	}
		return n * bilanganFaktorial(n-1)
}

func main() {
	var number int
	fmt.Println("Masukkan Bilangan Bulat dari 1-10 : ")
	fmt.Scan(&number)

	if number < 1 || number > 10 {
		fmt.Println("Perhitungan Tidak Dapat Dilakukan")
		return
	}
		fmt.Printf("Faktorial dari %d Adalah %d\n", number, bilanganFaktorial(number))
}
