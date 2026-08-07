// File handling is the process of creating, reading, writing, appending, renaming,
// and deleting files using the os package (and sometimes io/bufio).

// 0644 specifies the permissions assigned to the file when it is created,
// controlling who can read or write the file. In 0644,
// the owner gets read and write permission, while the group and others get read-only permission.

// []byte() converts a string into a byte slice because file operations work with raw bytes,
// and a byte slice allows Go to write or process the string data as binary data.

package main

import (
	"fmt"
	"os"
)

func main() {

	// ===============================
	// Create & Write
	// ===============================
	content := "Learning Go Backend"

	err := os.WriteFile("notes.txt", []byte(content), 0644)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("File Created & Written")

	// ===============================
	// Read
	// ===============================
	data, err := os.ReadFile("notes.txt")

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("\nFile Content:")
	fmt.Println(string(data))

	// ===============================
	// Append
	// ===============================
	file, err := os.OpenFile(
		"notes.txt",
		os.O_APPEND|os.O_WRONLY,
		0644,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer file.Close()

	file.WriteString("\nLearning Gin")

	// ===============================
	// Read Again
	// ===============================
	newData, _ := os.ReadFile("notes.txt")

	fmt.Println("\nUpdated Content:")
	fmt.Println(string(newData))

	// ===============================
	// File Info
	// ===============================
	info, _ := os.Stat("notes.txt")

	fmt.Println("\nName :", info.Name())
	fmt.Println("Size :", info.Size(), "bytes")
}
