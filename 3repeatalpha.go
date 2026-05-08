package main

import (
	"fmt"
)

func main() {
	fmt.Println(RepeatAlpha("abc"))
	fmt.Println(RepeatAlpha("Choumi."))
	fmt.Println(RepeatAlpha(""))
	fmt.Println(RepeatAlpha("abacadaba 01!"))
}
func RepeatAlpha(s string) string {

	result := ""

	for _, ch := range s {

		if ch >= 97 && ch <= 122 {
			repeatCount := int(ch) - int(97) + 1
			for i := 0; i < repeatCount; i++ {
				result += string(ch)
			}
		} else if ch >= 65 && ch <= 90 {
			repeatCount := int(ch) - int(65) + 1
			for i := 0; i < repeatCount; i++ {
				result += string(ch)
			}
		} else {
			result += string(ch)
		}
	}
	return result
}
