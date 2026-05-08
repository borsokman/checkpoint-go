package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) != 2 {
		return
	}

	inputStr := os.Args[1]

	fmt.Println(ExpandStr(inputStr))
}

func ExpandStr(inputStr string) string {

	if inputStr == "" {
		return ""
	}

	result := []rune{}
	inWord := false
	firstWord := true

	for _, ch := range inputStr {
		if ch != ' ' && ch != '\t' {
			if !firstWord && !inWord {
				result = append(result, ' ', ' ', ' ')
			}
			result = append(result, ch)
			inWord = true
			firstWord = false

		} else if inWord {
			inWord = false
		}
	}
	return string(result)
}
