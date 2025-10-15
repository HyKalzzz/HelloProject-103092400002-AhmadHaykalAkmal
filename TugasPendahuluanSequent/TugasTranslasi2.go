package main

import (
	"fmt"
)

const Nmax int = 100

func SeqSearch(A [NMAX]int, N int, X int) int {
	var idx int
	var k int

	idx = -1
	k = 0

	for idx == -1 && k < N {
		if A[k] == X {
			idx = k
		}
		k = k + 1
	}
	return idx
}

func main() {
	var A [NMAX]int
	var N, X, i int

	fmt.Println("Masukkan Jumlah elemen array: ")
	fmt.Scan(&N)

	for i = 0; i < N; i++ {
		fmt.Printf("Elemen ke-%d: ", i)
		fmt.Scan(&A[i])
	}

	fmt.Println("Masukkan nilai yang ingin dicari: ")
	fmt.Scan(&X)

	var hasil int = SeqSearch(A, N, X)
	if hasil != -1 {
		fmt.Printf("Ditemukan pada indeks ke-%d\n", hasil)
	} else {
		fmt.Println("Tidak Ditemukan")
	}
}
