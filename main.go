package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ProcessText handles all the logic: Hex, Bin, Casing, and Punctuation
func ProcessText(input string) string {
	words := strings.Fields(input)

	for i := 0; i < len(words); i++ {
		// 1. Hex and Bin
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
		} else if strings.HasPrefix(words[i], "(up,") && i > 0 {
			numStr := strings.TrimRight(words[i+1], ")")
			num, _ := strconv.Atoi(numStr)
			for j := 1; j <= num; j++ {
				if i-j >= 0 {
					words[i-j] = strings.ToUpper(words[i-j])
				}
			}
			words = append(words[:i], words[i+2:]...)
			i--
		} else if strings.HasPrefix(words[i], "(low,") && i > 0 {
			numStr := strings.TrimRight(words[i+1], ")")
			num, _ := strconv.Atoi(numStr)
			for j := 1; j <= num; j++ {
				if i-j >= 0 {
					words[i-j] = strings.ToLower(words[i-j])
				}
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

	// 2. Punctuation Spacing
	tempResult := strings.Join(words, " ")
	puncs := []string{".", ",", "!", "?", ":", ";"}
	for _, p := range puncs {
		tempResult = strings.ReplaceAll(tempResult, " "+p, p)
		tempResult = strings.ReplaceAll(tempResult, p, p+" ")
	}

	// 3. A vs An
	finalWords := strings.Fields(tempResult)
	for i := 0; i < len(finalWords)-1; i++ {
		lowerWord := strings.ToLower(finalWords[i])
		if lowerWord == "a" {
			nextWord := strings.ToLower(finalWords[i+1])
			if strings.ContainsAny(string(nextWord[0]), "aeiouh") {
				if finalWords[i] == "A" {
					finalWords[i] = "An"
				} else {
					finalWords[i] = "an"
				}
			}
		}
	}

	return strings.TrimSpace(strings.Join(finalWords, " "))
}

func main() {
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

	// Call the new ProcessText function
	result := ProcessText(string(content))

	os.WriteFile(args[1], []byte(result), 0644)
	fmt.Println("Successfully processed using ProcessText function!")
}
