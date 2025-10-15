package main

import "fmt"

func fibonacci(n int) int {
	if n == 1 || n == 2 {
		return 1
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

func main() {
	var number int
	fmt.Println("Masukkan Bilangan:")
	fmt.Scan(&number)

	if number < 1 || number > 20 {
		fmt.Println("Mohon Masukkan Bilangan Antara 1 Sampai Dengan 20")
		return
	}
		result := fibonacci(number)
		fmt.Printf("Bilangan Fibonacci ke-%d adalah %d\n", number, result)
}
