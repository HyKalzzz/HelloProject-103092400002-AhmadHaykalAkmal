package main

import "fmt"

type waktu struct {
	jam, menit, detik int
}

type kendaraan struct {
	jke, nopol  string
	jm, jk      waktu
	bea, durasi int
}

func hitungDurasi(jm, jk waktu) int {
	var mulai int = jm.jam*3600 + jm.menit*60 + jm.detik
	var selesai int = jk.jam*3600 + jk.menit*60 + jk.detik
	var durasi int = (selesai - mulai) / 3600

	if (selesai-mulai)%3600 > 0 {
		durasi++
	}
	return durasi
}

func hitungBiaya(k *kendaraan) {
	k.durasi = hitungDurasi(k.jm, k.jk)

	if k.jke == "mobil" {
		if k.durasi > 1 {
			k.bea = 5000 + (k.durasi-1)*2500
		} else {
			k.bea = 5000
		}
	} else if k.jke == "motor" {
		if k.durasi > 1 {
			k.bea = 2000 + (k.durasi-1)*1000
		} else {
			k.bea = 2000
		}
	}
}

func main() {
	var k01 kendaraan
	var jenis, nopol string
	var j1, m1, d1, j2, m2, d2 int

	fmt.Println("MASUKKAN JENIS KENDARAAN: ")
	fmt.Scan(&jenis)
	fmt.Println("MASUKKAN NOMOR POLISI: ")
	fmt.Scan(&nopol)

	fmt.Println("MASUKKAN WAKTU MASUK KENDARAAN: ")
	fmt.Scan(&j1, &m1, &d1)
	fmt.Println("MASUKKAN WAKTU KELUAR KENDARAAN: ")
	fmt.Scan(&j2, &m2, &d2)

	k01.jke = jenis
	k01.nopol = nopol
	k01.jm = waktu{jam: j1, menit: m1, detik: d1}
	k01.jk = waktu{jam: j2, menit: m2, detik: d2}

	hitungBiaya(&k01)

	fmt.Println("\n ---- Struk Parkir ----")
	fmt.Println("Jenis Kendaraan: ", k01.jke)
	fmt.Println("Nomor Polisi: ", k01.nopol)
	fmt.Println("Durasi Parkir: ", k01.durasi, "Jam")
	fmt.Println("Biaya Total: ", k01.bea)
}
