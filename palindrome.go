package main

import "fmt"

func main() {
	number := 12321

	original := number

	reversed := 0

	for number > 0 {
		digit := number % 10
		reversed = reversed*10 + digit
		number /= 10

	}
	if original == reversed {
		fmt.Println("Число является палиндромом")
	} else {
		fmt.Println("Число не является палиндромом")
	}
}
