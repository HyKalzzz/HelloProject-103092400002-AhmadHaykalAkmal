package main

import "fmt"

func hitungLingkaran(rad float64) (float64, float64) {
	var phi float64 = 3.14
	luas := phi * rad * rad
	keliling := 2 * phi * rad
	return luas, keliling
}

func hitungPersegi(s float64) (float64, float64) {
	luas := s * s
	keliling := 4 * s
	return luas, keliling
}

func hitungTotal(lL, lP, kL, kP float64) (float64, float64) {
	return lL + lP, kL + kP
}

func main() {
	var rad, s float64

	fmt.Println("Masukkan angka lingkaran dan sisi persegi (0 0 untuk keluar):")
	for {
		fmt.Scan(&rad, &s)
		if rad == 0 && s == 0 {
			break
		}

		lL, kL := hitungLingkaran(rad)
		lP, kP := hitungPersegi(s)
		totalLuas, totalKeliling := hitungTotal(lL, lP, kL, kP)

		fmt.Printf("%.2f %.2f %.2f %.2f %.2f %.2f %.2f %.2f\n", rad, s, lL, lP, kL, kP, totalLuas, totalKeliling)
	}
}
