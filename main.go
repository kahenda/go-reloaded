package main

import (
	"fmt"
	"os"
	"strconv" // NEW: Required for conversion
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) < 2 {
		return
	}

	content, _ := os.ReadFile(args[0])
	words := strings.Fields(string(content))

	// --- COMMIT 3 LOGIC: Hex and Bin ---
	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" && i > 0 {
			// Convert word before (hex) from Base 16 to Decimal
			val, _ := strconv.ParseInt(words[i-1], 16, 64)
			words[i-1] = fmt.Sprint(val)
			// Remove the "(hex)" tag
			words = append(words[:i], words[i+1:]...)
			i-- // Adjust index because we removed an element
		} else if words[i] == "(bin)" && i > 0 {
			// Convert word before (bin) from Base 2 to Decimal
			val, _ := strconv.ParseInt(words[i-1], 2, 64)
			words[i-1] = fmt.Sprint(val)
			// Remove the "(bin)" tag
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	result := strings.Join(words, " ")
	os.WriteFile(args[1], []byte(result), 0644)
	fmt.Println("Commit 3: Hex and Bin conversions complete!")
}
