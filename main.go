package main

import (
	"fmt" // Keep this and use it below
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) < 2 {
		return
	}

	content, _ := os.ReadFile(args[0])
	words := strings.Fields(string(content))

	result := strings.Join(words, " ")
	os.WriteFile(args[1], []byte(result), 0644)

	fmt.Println("File processed!") // Using fmt here fixes the error
}
