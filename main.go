package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// --- FILE HANDLING (Commit 2) ---
	args := os.Args[1:]
	if len(args) < 2 {
		fmt.Println("Usage: go run . sample.txt result.txt")
		return
	}

	content, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	words := strings.Fields(string(content))

	// --- PROCESSING LOOP ---
	for i := 0; i < len(words); i++ {

		// HEX & BIN (Commit 3)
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

		// SINGLE CASING (Commit 4)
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

	// --- JOIN AND SAVE (Commit 2) ---
	result := strings.Join(words, " ")
	err = os.WriteFile(args[1], []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("Commit 4 Complete: Hex, Bin, and Single Casing processed!")
}
