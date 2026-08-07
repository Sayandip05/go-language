// A struct in Go is a user-defined data type that groups related data of different
// types together under one name. It is commonly used to represent a real-world
// entity such as a User, Product, Employee, or Order.

package main

import "fmt"

func main() {
	type Student struct {
		Name  string
		Age   int
		Grade string
	}

	var student1 Student
	student1.Name = "Alice"
	student1.Age = 20
	student1.Grade = "A"

	fmt.Println("Student 1:", student1)
	fmt.Println("Name:", student1.Name)
	fmt.Println("Age:", student1.Age)
	fmt.Println("Grade:", student1.Grade)

	student2 := Student{Name: "Bob", Age: 22, Grade: "B"}
	fmt.Println("Student 2:", student2)
}
