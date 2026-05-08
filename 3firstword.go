package main

import (
	"fmt"
)

func main() {
	fmt.Print(FirstWord("hello there"))
	fmt.Print(FirstWord(""))
	fmt.Print(FirstWord("hello   .........  bye"))
}
func FirstWord(s string) string {

	result := ""

	for _, ch := range s {
		if ch == ' ' {
			break
		}
		result += string(ch)

	}
	return result + "\n"
}
