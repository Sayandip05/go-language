// package main

// import "fmt"

// func main() {
// 	fmt.Print("Enter your name: ")
// 	var name string
// 	fmt.Scanln(&name)
// 	fmt.Println("Hello, " + name + "!")
// }

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Println("Hello, " + name + "!")
}
