// A variadic function is a function that can accept zero or more arguments of the same type.
package main

import "fmt"

func add(numbers ...int) int {
	sum := 0
	for _, number := range numbers {
		sum += number
	}
	return sum
}

func main() {
	result1 := add(1, 2, 3)
	fmt.Println("Addition of 1, 2, 3:", result1)

	result2 := add(4, 5)
	fmt.Println("Addition of 4, 5:", result2)

	result3 := add()
	fmt.Println("Addition with no arguments:", result3)
}
