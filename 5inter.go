package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	Inter(s1, s2)
}

func Inter(s1, s2 string) {

	seen := make(map[rune]bool)

	for _, ch := range s1 {
		if Contain(s2, ch) && !seen[ch] {
			fmt.Print(string(ch))
			seen[ch] = true
		}
	}

	fmt.Println()

}

func Contain(s2 string, ch rune) bool {
	for _, c := range s2 {
		if c == ch {
			return true
		}
	}
	return false
}
