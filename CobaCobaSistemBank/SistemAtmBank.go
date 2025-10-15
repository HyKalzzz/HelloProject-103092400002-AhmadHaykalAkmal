package main

import "fmt"

func bank(saldo int, saldo1 int) int {
	var result int
	result = saldo - saldo1
	return (result)
}

func checkSaldo() {
	fmt.Println("SELAMAT DATANG DI BANK AHA")

	fmt.Println("SILAHKAN MASUKKAN PIN/PASSWORD ANDA")
	var pin1 int
	fmt.Scan(&pin1)

	fmt.Printf("BENAR!! %v\n", pin1)
}

func pilihanBahasa() {
	fmt.Println("SILAHKAN PILIH BAHASA: INDONESIA / ENGLISH")
	var name string
	fmt.Scan(&name)

	if name == "INDONESIA" {
		fmt.Println("LANJUT")
	} else if name == "ENGLISH" {
		fmt.Println("NEXT")
	} else {
		fmt.Println("BAHASA TIDAK DITEMUKAN / CANNOT FIND THE LANGUAGE")
	}
}

func menuPilihan() {
	fmt.Println("-------LIST MENU-------")
	var list = []string{
		"1. CHECK SALDO\n",
		"2. TARIK TUNAI\n",
		"3. EXIT\n",
	}

	fmt.Println(list)
	fmt.Println("PILIH / CHOOSE: ")
	var newList string
	fmt.Scan(&newList)

	if newList == "1" {
		fmt.Println("SALDO ANDA RP.500000")
	}
	fmt.Println("<- BACK TO LIST")
	var back string
	fmt.Scan(&back)

	if back == "YA" {
		fmt.Println(list)
		fmt.Println("PILIH / CHOOSE")
		var newList string
		fmt.Scan(&newList)
	}
}

func main() {
	checkSaldo()
	pilihanBahasa()
	menuPilihan()

	fmt.Println("BERAPA JUMLAH SALDO YANG ANDA INGIN AMBIL?")
	var v2 int = bank(100000, 50000)
	fmt.Scan(&v2)

	fmt.Println("PROSES MENCETAK STRUK")

	if v2 == 50000 {
		fmt.Printf("SISA SALDO ANDA %v", v2)
	}
	fmt.Println("\nSILAHKAN AMBIL KARTU ANDA")
}
