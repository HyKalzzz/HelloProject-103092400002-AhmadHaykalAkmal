package main

import "fmt"

const NMAX int = 10

type employee [NMAX]

type employee struct {
	employeeID, name, position, department string
	joinYear                               int
}

func main() {
	var data tabEmployee
	var nData int
	var cariID string

	fmt.Println("Masukkan jumlah data")
	fmt.Scan(&cariID)
	readData(&data, nData)
	printData(data, ndata)

	fmt.Print("Masukkan ID")
	fmt.Scan(&cariID)
	deleteData(&data, &nData, cariID)
	printData(data, ndata)
}

func readData(A *tabEmployee, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].employeeID)
		fmt.Scan(&A[i].name)
		fmt.Scan(&A[i].position)
		fmt.Scan(&A[i].department)
		fmt.Scan(&A[i].joinYear)
	}
}

func printData(A tabEmployee, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(A[i].employeeID)
		fmt.Println(A[i].name)
		fmt.Println(A[i].position)
		fmt.Println(A[i].department)
		fmt.Println(A[i].joinYear)
	}
}

func findData(A tabEmployee, n *int, bld string) int {
	var left, right, mid, idx int
	idx = -1
	left = 0
	right = n - 1
	for left <= right && idx == -1 {
		mid = (left + right) / 2
		if A[mid].employeeId == bld {
			idx = mid
		} else if A[mid].employeeId < bld {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return idx
}

func deleteData(A tabEmployee, n *int, bld string) {
	var idx, i int
	idx = findData(*A, *n, bld)
	if idx != -1 {
		for i = idx; i < *n-1; i++ {
			A[i] = A[i+1]
		}
		*n--
	}
}
