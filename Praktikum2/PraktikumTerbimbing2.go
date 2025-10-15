package main

import "fmt"

type mahasiswa struct {
	nama    string
	nim     string
	nilai   float64
	jurusan string
}

func main() {
	var mhsw1, mhsw2, mhsw3 mahasiswa

	fmt.Println("Masukkan Data Mahasiswa 1")
	bacaDataMhsw(&mhsw1)
	fmt.Println("Masukkan Data Mahasiswa 2")
	bacaDataMhsw(&mhsw2)
	fmt.Println("Masukkan Data Mahasiswa 3")
	bacaDataMhsw(&mhsw3)

	fmt.Println("\nData Mahasiswa")
	cetakDataMhsw(mhsw1)
	cetakDataMhsw(mhsw2)
	cetakDataMhsw(mhsw3)

	var rata float64 = rataRataNilai(mhsw1, mhsw2, mhsw3)
	fmt.Printf("\nRata-rata Nilai Kelas: %.2f\n", rata)

	var terbaik mahasiswa
	terbaik = nilaiTertinggi(mhsw1, mhsw2, mhsw3)
	fmt.Printf("\nMahasiswa dengan Nilai tertinggi: %s, dengan Nim: %s, memperoleh Nilai: %.2f\n, Dari Jurusan %s", terbaik.nama, terbaik.nim, terbaik.nilai, terbaik.jurusan)
}

func bacaDataMhsw(m *mahasiswa) {
	fmt.Println("Masukkan Nama Mahasiswa:")
	fmt.Scan(&m.nama)
	fmt.Println("Masukkan Nim Mahasiswa:")
	fmt.Scan(&m.nim)
	fmt.Println("Masukkan Nilai Mahasiswa:")
	fmt.Scan(&m.nilai)
	fmt.Println("Masukkan Jurusan Mahasiswa:")
	fmt.Scan(&m.jurusan)
}

func cetakDataMhsw(m mahasiswa) {
	fmt.Printf("Nama: %s, Nim %s, Nilai %.2f\n, Jurusan %s", m.nama, m.nim, m.nilai, m.jurusan)
}

func rataRataNilai(m1, m2, m3 mahasiswa) float64 {
	return (m1.nilai + m2.nilai + m3.nilai) / 3
}

func nilaiTertinggi(m1, m2, m3 mahasiswa) mahasiswa {
	var terbaik mahasiswa

	if m1.nilai >= m2.nilai && m1.nilai >= m3.nilai {
		terbaik = m1
	} else if m2.nilai >= m1.nilai && m2.nilai >= m3.nilai {
		terbaik = m2
	} else {
		terbaik = m3
	}
	return terbaik
}
