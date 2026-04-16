package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// --- FILE HANDLING ---
	args := os.Args[1:]
	if len(args) < 2 {
		fmt.Println("Usage: go run . <input.txt> <output.txt>")
		return
	}

	content, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	words := strings.Fields(string(content))

	// --- THE PROCESSING LOOP (Tags & Casing) ---
	for i := 0; i < len(words); i++ {
		// Hex & Bin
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
		// Single Casing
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
				words[i-1] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
			}
			words = append(words[:i], words[i+1:]...)
			i--
		// Numbered Casing
		} else if strings.HasPrefix(words[i], "(up,") && i > 0 {
			numStr := strings.TrimRight(words[i+1], ")")
			num, _ := strconv.Atoi(numStr)
			for j := 1; j <= num; j++ {
				if i-j >= 0 { words[i-j] = strings.ToUpper(words[i-j]) }
			}
			words = append(words[:i], words[i+2:]...)
			i--
		} else if strings.HasPrefix(words[i], "(low,") && i > 0 {
			numStr := strings.TrimRight(words[i+1], ")")
			num, _ := strconv.Atoi(numStr)
			for j := 1; j <= num; j++ {
				if i-j >= 0 { words[i-j] = strings.ToLower(words[i-j]) }
			}
			words = append(words[:i], words[i+2:]...)
			i--
		} else if strings.HasPrefix(words[i], "(cap,") && i > 0 {
			numStr := strings.TrimRight(words[i+1], ")")
			num, _ := strconv.Atoi(numStr)
			for j := 1; j <= num; j++ {
				if i-j >= 0 {
					word := words[i-j]
					words[i-j] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
				}
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
	}

	// --- PUNCTUATION & GRAMMAR POLISH ---
	tempResult := strings.Join(words, " ")
	
	// Fix Spacing for ., !, ?, :, ;
	puncs := []string{".", ",", "!", "?", ":", ";"}
	for _, p := range puncs {
		tempResult = strings.ReplaceAll(tempResult, " "+p, p)
		tempResult = strings.ReplaceAll(tempResult, p, p+" ")
	}

	// Fix A to An
	finalWords := strings.Fields(tempResult)
	for i := 0; i < len(finalWords)-1; i++ {
		lowerWord := strings.ToLower(finalWords[i])
		if lowerWord == "a" {
			nextWord := strings.ToLower(finalWords[i+1])
			if strings.ContainsAny(string(nextWord[0]), "aeiouh") {
				if finalWords[i] == "A" { finalWords[i] = "An" } else { finalWords[i] = "an" }
			}
		}
	}

	// Final Formatting
	finalResult := strings.Join(finalWords, " ")
	finalResult = strings.ReplaceAll(finalResult, "  ", " ") // Remove double spaces
	finalResult = strings.TrimSpace(finalResult)

	// --- WRITE TO FILE ---
	err = os.WriteFile(args[1], []byte(finalResult), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("Success: Final Commit complete!")
}
