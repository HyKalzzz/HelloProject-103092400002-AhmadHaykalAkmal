package main

import "fmt"

const Nmax int = 10

type karyawan struct {
	karyawanID, name, position, department string
	joinYear                               int
}

type tabKaryawan [Nmax]karyawan

func main() {
	var data tabKaryawan
	var nData int
	var karyawanID string

	fmt.Println("Masukkan Data Karyawan: ")
	fmt.Scan(&nData)

	readData(&data, &nData)

	fmt.Println("Masukkan Karyawan Id yang ingin Dihapus: ")
	fmt.Scan(&karyawanID)

	hapusData(&data, &nData, karyawanID)

	fmt.Println("Data Karyawan Setelah Dihapus: ")
	printData(data, nData)

}

func printData(A tabKaryawan, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(A[i].karyawanID, A[i].name, A[i].position, A[i].department, A[i].joinYear)
	}
}

func readData(A *tabKaryawan, n *int) {
	var i int
	fmt.Println("Masukan Karyawan Id, name, position, department, joinYear")
	for i = 0; i < *n; i++ {
		fmt.Scan(&A[i].karyawanID, &A[i].name, &A[i].position, &A[i].department, &A[i].joinYear)
	}
}

func cariData(A tabKaryawan, n int, bld string) int {
	var i, idx int
	idx = -1
	i = 0
	for i < n && idx == -1 {
		if A[i].karyawanID == bld {
			idx = i
		}
		i++
	}
	return idx
}

func hapusData(A *tabKaryawan, n *int, bId string) {
	var idx, i int
	idx = cariData(*A, *n, bId)
	if idx != -1 {
		for i = idx; i < *n-1; i++ {
			A[i] = A[i+1]
		}
		*n--
	} else {
		fmt.Println("Data Not Found")
	}
}
