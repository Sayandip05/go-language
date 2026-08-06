// Generics allow you to write functions and data structures
// that work with multiple data types without duplicating code.

// Problem Without Generics

// Suppose you want to add two integers.

// func AddInt(a int, b int) int {
// 	return a + b
// }

// Now you want to add floats.

// func AddFloat(a float64, b float64) float64 {
// 	return a + b
// }

// Now strings.

// func AddString(a string, b string) string {
// 	return a + b
// }

// Three almost identical functions.

package main

import "fmt"

// Generic function to add two values of any type that supports addition.
func Add[T int | float64 | string](a T, b T) T {
	return a + b
}

func main() {
	// Adding integers
	intResult := Add(5, 10)
	fmt.Println("Addition of integers:", intResult)

	// Adding floats
	floatResult := Add(5.5, 10.2)
	fmt.Println("Addition of floats:", floatResult)

	// Adding strings
	stringResult := Add("Hello, ", "World!")
	fmt.Println("Addition of strings:", stringResult)
}
