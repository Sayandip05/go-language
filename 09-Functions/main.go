package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func main() {
	var num1, num2 int
	fmt.Print("Enter 1st number: ")
	fmt.Scanln(&num1)
	fmt.Print("Enter 2nd number: ")
	fmt.Scanln(&num2)

	result := add(num1, num2)
	fmt.Println("Addition:", result)
}
