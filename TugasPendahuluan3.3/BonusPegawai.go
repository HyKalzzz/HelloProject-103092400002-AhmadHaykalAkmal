package main

import "fmt"

type pegawai struct {
	nama                  string
	gajiPokok, besarBonus float64
	masaKerja             int
}

func main() {
	var p pegawai

	fmt.Println("Masukkan nama:")
	fmt.Scan(&p.nama)
	fmt.Println("Masukkan gaji pokok:")
	fmt.Scan(&p.gajiPokok)
	fmt.Println("Masukkan lama masa kerja:")
	fmt.Scan(&p.masaKerja)

	hitungBonus(&p)

	fmt.Printf("Pegawai dengan nama %s mendapatkan bonus sebesar Rp. %.2f\n", p.nama, p.besarBonus)

}

func hitungBonus(p *pegawai) {
	var angkaPengali float64

	if p.masaKerja >= 10 {
		angkaPengali = 1.5
	} else if p.masaKerja >= 5 {
		angkaPengali = 0.75
	} else {
		angkaPengali = 0.5
	}

	p.besarBonus = p.gajiPokok * angkaPengali

}
