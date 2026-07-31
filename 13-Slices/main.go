package main

import "fmt"

func main() {
	numbers := []int{10, 20, 30, 40, 50}

	fmt.Println("Slice:", numbers)
	fmt.Println("Length of slice:", len(numbers))

	for i := 0; i < len(numbers); i++ {
		fmt.Printf("Element at index %d: %d\n", i, numbers[i])
	}
}
