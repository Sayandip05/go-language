// An Enum (Enumeration) is a custom type that represents a fixed set of constant values.
// iota is a special identifier that automatically increments by 1 for each constant declaration inside a const block.
package main

import "fmt"

const (
	Developer = iota
	Manager
	Designer
	Tester
)

func main() {

	fmt.Println(Developer)

	fmt.Println(Manager)

	fmt.Println(Designer)

	fmt.Println(Tester)

}
