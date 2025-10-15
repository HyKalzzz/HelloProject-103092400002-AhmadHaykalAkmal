package main

import "fmt"

const Nmax int = 99

type tabInt [Nmax]int

func main() {
	var data tabInt
	var nData int

	fmt.Println("Masukkan Jumlah Data: ")
	fmt.Scan(&nData)

	bacaData(&data, nData)

	fmt.Println("Data Sebelum Di Urutkan: ")
	cetakData(data, nData)

	selectionSort(&data, nData)

	fmt.Println("Data Setelah Di Urutkan: ")
	cetakData(data, nData)
}

func bacaData(A *tabInt, N int) {
	for i := 0; i < N; i++ {
		fmt.Printf("Masukkan Data ke-%d: ", i)
		fmt.Scan(&(*A)[i])
	}
}

func cetakData(A tabInt, N int) {
	for i := 0; i < N; i++ {
		fmt.Println(A[i])
	}
}

func selectionSort(A *tabInt, N int) {
	var i, idx, pass int
	var temp int

	pass = 1
	for pass < N {
		idx = pass - 1
		i = pass

		for i < N {
			if (*A)[i] > (*A)[idx] {
				idx = i
			}
			i++
		}

		temp = (*A)[pass-1]
		(*A)[pass-1] = (*A)[idx]
		(*A)[idx] = temp

		pass++
	}
}
