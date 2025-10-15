package main

import "fmt"

type titik struct {
	x, y float64
}

type lingkaran struct {
	titikPusat titik
	radius     float64
	luas       float64
	keliling   float64
}

func main() {}

func hitungLuas(r float64, Pi float64) float64 {
	var luas = Pi * r * r
	return luas
}

func hitungKeliling(r float64, Pi float64) float64 {
	var keliling = 2 * Pi * r
	return keliling
}

func dataLingkaran(l lingkaran) {
	var lingk lingkaran
	fmt.Println("Masukkan titik x:")
	fmt.Scan(&lingk.titikPusat.x)
	fmt.Println("Masukkan titik y:")
	fmt.Scan(&lingk.titikPusat.y)
	fmt.Println("Masukkan Radius:")
	fmt.Scan(&lingk.radius)

	lingk.luas = hitungLuas(lingk.radius)
	lingk.keliling = hitungKeliling(lingk.radius)

	return lingk
}
