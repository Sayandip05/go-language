package main

import "fmt"

func main() {
	student := make(map[int]string)
	student[1] = "Alice"
	student[2] = "Bob"
	student[3] = "Charlie"

	fmt.Println("Student Map:", student)
	fmt.Println("Length of map:", len(student))
	fmt.Println(student[1])

	for id, name := range student {
		fmt.Printf("Student ID: %d, Name: %s\n", id, name)
	}
	delete(student, 2)
	fmt.Println("Student Map:", student)

}
