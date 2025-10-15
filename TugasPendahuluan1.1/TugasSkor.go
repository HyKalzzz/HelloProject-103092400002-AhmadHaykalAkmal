package main

import "fmt"

func main() {
	var n, gol, kegolan, jumlahMenang, jumlahDraw, jumlahKalah, jumlahGol, jumlahKegolan, jumlahSelisihGol int
	fmt.Print("Masukkan jumlah pertandingan: ")
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Print("Masukkan skor pertandingan (gol kebobolan): ")
		fmt.Scan(&gol, &kegolan)

		if gol > kegolan {
			jumlahMenang++
		} else if gol == kegolan {
			jumlahDraw++
		} else {
			jumlahKalah++
		}
		jumlahGol, jumlahKegolan, jumlahSelisihGol = jumlahGol+gol, jumlahKegolan+kegolan, jumlahSelisihGol+(gol-kegolan)

	}

	fmt.Printf("%d %d %d %d %d %d %d %d\n", n, jumlahMenang, jumlahDraw, jumlahKalah, jumlahGol, jumlahKegolan, jumlahSelisihGol, (jumlahMenang*3)+jumlahDraw)
}
