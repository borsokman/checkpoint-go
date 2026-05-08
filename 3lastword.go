package main

import (
	"fmt"
)

func main() {
	fmt.Print(LastWord("this        ...       is sparta, then again, maybe    not"))
	fmt.Print(LastWord(" lorem,ipsum "))
	fmt.Print(LastWord(" "))
}
func LastWord(s string) string {

	if s == "" {
		return "\n"
	}

	result := ""

	lastW := false

	for i := len(s) - 1; i >= 0; i-- {
		if s[i] != ' ' && !lastW {
			lastW = true
		}
		if lastW {
			if s[i] == ' ' {
				break
			}
			result = string(s[i]) + result
		}
	}
	return result + "\n"
}
