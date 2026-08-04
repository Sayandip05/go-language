// package main

// import "fmt"

// // Struct
// type Employee struct {
// 	Name   string
// 	Salary float64
// }

// // Method
// func (e Employee) DisplayInfo() {
// 	fmt.Println("Employee Name:", e.Name)
// 	fmt.Println("Employee Salary:", e.Salary)
// }

// func main() {

// 	emp := Employee{
// 		Name:   "Sayandip",
// 		Salary: 75000,
// 	}

//		emp.DisplayInfo()
//	}
package main

import "fmt"

type Employee struct {
	Name   string
	Salary float64
}

func (e *Employee) IncreaseSalary(amount float64) {
	e.Salary += amount
}

func main() {

	emp := Employee{
		Name:   "Sayandip",
		Salary: 50000,
	}

	emp.IncreaseSalary(10000)

	fmt.Println(emp.Salary)
}
