package main

import "fmt"

func main() {
	num := 10
	pointer := &num

	fmt.Println("Value of num:", num)
	fmt.Println("Address of num:", pointer)
	fmt.Println("Value at address pointed to by pointer:", *pointer)

	*pointer = 20

	fmt.Println("New value of num:", num)
}
