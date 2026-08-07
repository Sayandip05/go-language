// Why does Go return error instead of using exceptions?

// Go uses explicit error handling because errors are considered a normal part of program execution.
// Functions that can fail return an error value, allowing the caller to decide how to handle it.
// This makes the control flow easier to understand and avoids hidden exception paths.

// Go uses explicit error handling: functions commonly return an error value along with
// their result, and the caller is expected to check whether the error is nil and decide
// what to do if an error occurred.

package main

import (
	"errors"
	"fmt"
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("Cannot divide by zero")
	}
	return a / b, nil
}

func main() {
	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}
}
