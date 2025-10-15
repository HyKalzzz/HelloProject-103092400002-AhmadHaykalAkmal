package main

import "fmt"

const Nmax int = 10

type employee struct{
	employeeID, name, position, department string
	joinYear                               int
}

type tabemployee [Nmax]employee

func main(){
	var data tabemployee
	var nData int
	var employeeID string

	fmt.Println("Masukkan Data Employee: ")
	fmt.Scan(&nData)

	readData(&data, &nData)

	fmt.Println("Masukkan Employee Id yang ingin Dihapus: ")
	fmt.Scan(&employeeID)
	
	hapusData(&data, &nData, employeeID)

	fmt.Println("Data Employee Setelah Dihapus: ")
	printData(data, nData)

}

func printData(A tabemployee, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(A[i].employeeID)
		fmt.Println(A[i].name)
		fmt.Println(A[i].position)
		fmt.Println(A[i].department)
		fmt.Println(A[i].joinYear)
	}
}

func readData(A *tabemployee, n *int) {
	var i int
	fmt.Println("Masukan Employee Id, name, position,department,joinYear")
	for i = 0; i < *n; i++ {
		fmt.Scan(&A[i].employeeID, &A[i].name, &A[i].position, &A[i].department, &A[i].joinYear)
	}
}

func cariData(A tabemployee, n int, bId string) int {
	var left, right, mid, idx int
	idx = -1
	left = 0
	right = n - 1
	for left <= right && idx == -1 {
		mid = (left + right) / 2
		if A[mid].employeeID == bId {
			idx = mid
		} else if A[mid].employeeID < bId {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return idx
}

func hapusData(A *tabemployee, n *int, bId string) {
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