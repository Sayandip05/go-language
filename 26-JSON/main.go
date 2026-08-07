// JSON (JavaScript Object Notation) is a lightweight text-based data interchange format
// used to exchange structured data between applications.

package main

import (
	"encoding/json"
	"fmt"
)

// Struct
type User struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

// Marshaling is the process of converting data from a Go object or data structure into
//  a format that can be stored or transmitted, such as JSON, XML, or bytes.

func main() {

	// ==========================================
	// Marshal (Struct -> JSON)
	// ==========================================

	user := User{
		Name:  "Sayandip",
		Age:   21,
		Email: "sayandip@gmail.com",
	}

	jsonData, err := json.Marshal(user)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Struct -> JSON")
	fmt.Println(string(jsonData))

	// Unmarshaling is the process of converting data from a serialized format,
	// such as JSON, back into a Go data structure that the program can work with.

	// ==========================================
	// Unmarshal (JSON -> Struct)
	// ==========================================

	jsonString := `{
		"name":"Rahul",
		"age":25,
		"email":"rahul@gmail.com"
	}`

	var newUser User

	err = json.Unmarshal([]byte(jsonString), &newUser) // &newUser -> fill this struct

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("\nJSON -> Struct")
	fmt.Println("Name :", newUser.Name)
	fmt.Println("Age  :", newUser.Age)
	fmt.Println("Email:", newUser.Email)
}
