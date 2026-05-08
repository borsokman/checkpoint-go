package main

import (
	"fmt"
)

func main() {
	fmt.Println(IsCapitalized("Hello! How are you?"))
	fmt.Println(IsCapitalized("Hello How Are You"))
	fmt.Println(IsCapitalized("Whats 4this 100K?"))
	fmt.Println(IsCapitalized("Whatsthis4"))
	fmt.Println(IsCapitalized("!!!!Whatsthis4"))
	fmt.Println(IsCapitalized(""))
}
func IsCapitalized(s string) bool {

	if s == "" {
		return false
	}

	inWord := false

	for _, ch := range s {
		if ch == ' ' {
			inWord = false
		} else if !inWord {
			inWord = true
			if ch >= 'a' && ch <= 'z' {
				return false
			}
		}
	}
	return true
}
