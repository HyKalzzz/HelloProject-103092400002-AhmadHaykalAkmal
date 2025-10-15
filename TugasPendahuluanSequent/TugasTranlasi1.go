package main

import "fmt"

const NMax int = 100

type TabInt [NMax]int

func seqSearch(T tabInt, N int, x int) bool {
	var ketemu bool
	var k int = 0

	ketemu = false

	for !ketemu && k < N {
		if T[k] == x {
			ketemu = true
		} else {
			k = k + 1
		}
	}
	return ketemu
}

func main() {
	var T [NMax]int
	var N, x, i int

	fmt.Println("Masukkan Jumlah elemen Array: ")
	fmt.Scan(&N)

	for i = 0; i < N; i++ {
		fmt.Printf("Elemen ke-%d: ", i)
		fmt.Scan(&T[i])
	}

	fmt.Println("Masukkan Nilai yang ingin dicari: ")
	fmt.Scan(&x)

	if seqSearch(T, N, x) {
		fmt.Println("Ditemukan")
	} else {
		fmt.Println("Tidak Ditemukan")
	}

}
