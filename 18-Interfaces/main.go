package main

import "fmt"

// =======================================
// STEP 1: Interface (Contract)
// =======================================

// Any type that has a Work() method
// automatically implements this interface.
type Worker interface {
	Work()
}

// =======================================
// STEP 2: Struct 1
// =======================================

// Employee stores data.
type Developer struct {
	Name string
}

// Method attached to Developer.
// Because Developer has Work(),
// it automatically implements Worker.
func (d Developer) Work() {
	fmt.Println(d.Name, "is writing Go code.")
}

// =======================================
// STEP 3: Struct 2
// =======================================

// Another struct.
type Manager struct {
	Name string
}

// Manager also has Work().
// So Manager also implements Worker.
func (m Manager) Work() {
	fmt.Println(m.Name, "is managing the project.")
}

// =======================================
// STEP 4: Function Using Interface
// =======================================

// This function accepts ANY type
// that satisfies the Worker interface.
func StartWorking(w Worker) {

	fmt.Println("Starting work...")

	// Calls the correct Work() method
	// depending on which struct was passed.
	w.Work()

	fmt.Println("--------------------")
}

// =======================================
// MAIN
// =======================================

func main() {

	// Create Developer object
	dev := Developer{
		Name: "Sayandip",
	}

	// Create Manager object
	manager := Manager{
		Name: "Rahul",
	}

	// Both structs can be passed
	// because both implement Worker.
	StartWorking(dev)

	StartWorking(manager)

}
