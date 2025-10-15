package main

import "fmt"

const NMAX int = 10

type bookss struct {
	bookId, tittle, author, genre string
	pubyear                       int
}

type tabBooks [NMAX]bookss

func main() {
	var data tabBooks
	var nData int
	var bookId string

	fmt.Println("Masukkan Data Buku: ")
	fmt.Scan(&nData)

	readData(&data, &nData)

	fmt.Println("Masukkan Data Buku yang ingin Dihapus: ")
	fmt.Scan(&bookId)
	printData(data, nData)
	hapusData(&data, &nData, bookId)

	fmt.Println("Data Buku Setelah Dihapus: ")
	printData(data, nData)

}

func printData(A tabBooks, n int) {
	for i := 0; i < n; i++ {
		fmt.Println("bookId: ", A[i].bookId)
		fmt.Println("title: ", A[i].tittle)
		fmt.Println("author: ", A[i].author)
		fmt.Println("genre: ", A[i].genre)
		fmt.Println("pubyear: ", A[i].pubyear)
	}
}

func readData(A *tabBooks, n *int) {
	var i int
	fmt.Println("Masukan book Id, title, author, genre, pubyear")
	for i = 0; i < *n; i++ {
		fmt.Scan(&A[i].bookId, &A[i].tittle, &A[i].author, &A[i].genre, &A[i].pubyear)
	}
}

func cariData(A tabBooks, n int, bId string) int {
	var left, right, mid, idx int
	idx = -1
	left = 0
	right = n - 1
	for left <= right && idx == -1 {
		mid = (left + right) / 2
		if A[mid].bookId == bId {
			idx = mid
		} else if A[mid].bookId < bId {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return idx
}

func hapusData(A *tabBooks, n *int, bId string) {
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
