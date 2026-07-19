package main

import "fmt"

func main() {
	fmt.Println("Constants in Go")
	const pi float64 = 3.14159
	const e = 2.71828
	const greeting string = "Hello, Go!"

	fmt.Println("The value of pi is:", pi)
	fmt.Println("The value of e is:", e)
	fmt.Println("The value of greeting is:", greeting)
	fmt.Printf("Type of pi %T\n", pi)
	fmt.Printf("Type of e %T\n", e)
	fmt.Printf("Type of greeting %T\n", greeting)
}
