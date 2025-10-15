package main

import (
	"fmt"
)

const NMAX = 1024

type Komik struct {
	id      string
	judul   string
	penulis string
	stok    int
}

type tabKomik [NMAX]Komik

func bacaData(data *tabKomik, n *int) {
	fmt.Println("Masukkan Data Komik:(ID JUDUL PENULIS STOK) ")
	for {
		var id, judul, penulis string
		var stok int
		fmt.Scan(&id, &judul, &penulis, &stok)
		if id == "none" && judul == "none" && penulis == "0" && stok == 0 {
			return
		}
		data[*n].id = id
		data[*n].judul = judul
		data[*n].penulis = penulis
		data[*n].stok = stok

		*n = *n + 1
	}
}

func cetakData(data tabKomik, n int) {
	fmt.Println("=================================================")
	fmt.Println("                    DATA KOMIK              ")
	fmt.Println("=================================================")
	fmt.Println("ID         JUDUL                PENULIS            STOK ")
	for i := 0; i < n; i++ {
		fmt.Printf("%-10s %-20s %-15s %5d\n", data[i].id, data[i].judul, data[i].penulis, data[i].stok)
	}
	fmt.Println("=================================================")
}

func judulKomik(data tabKomik, n int, x string) string {
	for i := 0; i < n; i++ {
		if data[i].id == x {
			return data[i].judul
		}
	}
	return "none"
}

func totalStok(data tabKomik, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += data[i].stok
	}
	return total
}

func penulisKomik(data tabKomik, n int, x string) string {
	low := 0
	high := n - 1
	for low <= high {
		mid := (low + high) / 2
		if data[mid].id == x {
			return data[mid].penulis
		}
		if data[mid].id < x {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return "none"
}

func urutIdKomik(data *tabKomik, n int) {
	i := 0
	for i < n-1 {
		minIdx := i
		j := i + 1
		for j < n {
			if data[j].id < data[minIdx].id {
				minIdx = j
			}
			j = j + 1
		}
		tmp := data[i]
		data[i] = data[minIdx]
		data[minIdx] = tmp
		i = i + 1
	}
}

func urutStokKomik(data *tabKomik, n int) {
	i := 1
	for i < n {
		tmp := data[i]
		j := i - 1
		for j >= 0 && data[j].stok < tmp.stok {
			data[j+1] = data[j]
			j = j - 1
		}
		data[j+1] = tmp
		i = i + 1
	}
}

func main() {
	var data tabKomik
	var nData int
	var id string

	bacaData(&data, &nData)

	cetakData(data, nData)

	fmt.Scan(&id)
	fmt.Println("Judul komik:", judulKomik(data, nData, id))

	fmt.Println("Total stok:", totalStok(data, nData))

	urutIdKomik(&data, nData)
	cetakData(data, nData)

	fmt.Scan(&id)
	fmt.Println("Nama penulis:", penulisKomik(data, nData, id))

	urutStokKomik(&data, nData)
	cetakData(data, nData)
}
