package main

import (
	"fmt"
	"strings"
)

func main() {

	// =====================================
	// 1. Create String
	// =====================================
	name := "Sayandip"

	fmt.Println("Name:", name)

	// =====================================
	// 2. Length
	// =====================================
	fmt.Println("\nLength:", len(name))

	// =====================================
	// 3. Uppercase & Lowercase
	// =====================================
	fmt.Println("\nUpper:", strings.ToUpper(name))
	fmt.Println("Lower:", strings.ToLower(name))

	// =====================================
	// 4. Contains
	// =====================================
	fmt.Println("\nContains 'dip':", strings.Contains(name, "dip"))

	// =====================================
	// 5. Replace
	// =====================================
	newName := strings.Replace(name, "dip", "deep", 1)

	fmt.Println("\nReplace:", newName)

	// =====================================
	// 6. Split
	// =====================================
	email := "sayandip@gmail.com"

	parts := strings.Split(email, "@")

	fmt.Println("\nUsername:", parts[0])
	fmt.Println("Domain:", parts[1])
	fmt.Printf("type of the parts: %T\n", parts)
	// =====================================
	// 7. Join
	// =====================================
	words := []string{"Go", "is", "Awesome"}

	sentence := strings.Join(words, " ")

	fmt.Println("\nJoin:", sentence)

	// =====================================
	// 8. Trim Space
	// =====================================
	text := "   Hello Go   "

	fmt.Println("\nTrim:", strings.TrimSpace(text))

	// =====================================
	// 9. Prefix & Suffix
	// =====================================
	fmt.Println("\nStarts with 'Say':", strings.HasPrefix(name, "Say"))
	fmt.Println("Ends with 'dip':", strings.HasSuffix(name, "dip"))

	// =====================================
	// 10. Compare
	// =====================================
	fmt.Println("\nEqual:", name == "Sayandip")
}
