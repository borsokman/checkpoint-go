package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) != 3 {
		fmt.Println()
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	Union(s1, s2)

}

func Union(s1, s2 string) {

	result := ""

	AlreadyInResult := func(ch rune) bool {

		for _, r := range result {
			if r == ch {
				return true
			}

		}
		return false

	}

	for _, ch := range s1 {
		if !AlreadyInResult(ch) {
			result += string(ch)
		}
	}

	for _, ch := range s2 {
		if !AlreadyInResult(ch) {
			result += string(ch)
		}
	}
	fmt.Println(result)
}
