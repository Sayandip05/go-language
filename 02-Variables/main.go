package main

import "fmt"

func main() {
	a := 10
	b := 20
	var c int = 30
	var d float32 = 40.5
	var e string = "Hello, Go!"

	fmt.Println("The value of a is:", a)
	fmt.Println("The value of b is:", b)
	fmt.Println("The value of c is:", c)
	fmt.Println("The value of d is:", d)
	fmt.Println("The value of e is:", e)
	fmt.Printf("Type of a %T\n", a)
	fmt.Printf("Type of b %T\n", b)
	fmt.Printf("Type of c %T\n", c)
	fmt.Printf("Type of d %T\n", d)
	fmt.Printf("Type of e %T\n", e)
	fmt.Println("The sum of a and b is:", a+b+c)
}
