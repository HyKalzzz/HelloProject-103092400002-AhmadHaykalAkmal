package main

import "fmt"

func persamaanMtk(a, b int) int {
	if b == 0 {
		return a
	}
		return persamaanMtk(b, a%b)
}

func main() {
	var x, y int
	fmt.Println("Masukkan dua angka: ")
	fmt.Scan(&x, &y)

	fmt.Printf("FPB dari %d dan %d adalah %d\n", x, y, persamaanMtk(x, y))
}
