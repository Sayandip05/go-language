package main

import "fmt"

func main() {

	var a, b int
	fmt.Print("Enter 1st number: ")
	fmt.Scanln(&a)
	fmt.Print("Enter 2nd number: ")
	fmt.Scanln(&b)

	fmt.Println("Addition:", a+b)
	fmt.Println("Subtraction:", a-b)
	fmt.Println("Multiplication:", a*b)
	fmt.Println("Division:", a/b)
}
