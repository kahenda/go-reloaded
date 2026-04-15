package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// --- COMMIT 2: FILE HANDLING ---
	args := os.Args[1:]
	if len(args) < 2 {
		fmt.Println("Usage: go run . <input.txt> <output.txt>")
		return
	}

	// Read from sample.txt
	content, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	// Split into words
	words := strings.Fields(string(content))

	// --- THE PROCESSING LOOP (Commits 3 & 4) ---
	for i := 0; i < len(words); i++ {

		// COMMIT 3: Hex and Bin
		if words[i] == "(hex)" && i > 0 {
			val, _ := strconv.ParseInt(words[i-1], 16, 64)
			words[i-1] = fmt.Sprint(val)
			words = append(words[:i], words[i+1:]...)
			i--
		} else if words[i] == "(bin)" && i > 0 {
			val, _ := strconv.ParseInt(words[i-1], 2, 64)
			words[i-1] = fmt.Sprint(val)
			words = append(words[:i], words[i+1:]...)
			i--

		// COMMIT 4: Single Casing (up, low, cap)
		} else if words[i] == "(up)" && i > 0 {
			words[i-1] = strings.ToUpper(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		} else if words[i] == "(low)" && i > 0 {
			words[i-1] = strings.ToLower(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		} else if words[i] == "(cap)" && i > 0 {
			word := words[i-1]
			if len(word) > 0 {
				// Capitalize: First letter to Upper, rest to Lower
				words[i-1] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	// --- COMMIT 2: JOIN AND SAVE ---
	result := strings.Join(words, " ")
	err = os.WriteFile(args[1], []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("Success: Commit 4 processed!")
}
