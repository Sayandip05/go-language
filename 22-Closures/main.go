// A closure is an anonymous function that captures and remembers variables from its surrounding scope,
// even after the outer function has finished executing.

package main

import "fmt"

func Counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	counter := Counter()
	fmt.Println(counter())
	fmt.Println(counter())
	fmt.Println(counter())
}
