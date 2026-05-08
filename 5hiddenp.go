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

	if HiddenP(s1, s2) {
		fmt.Println(1)
	} else {
		fmt.Println(0)
	}

}

func HiddenP(s1, s2 string) bool {

	if s1 == "" {
		return true
	}

	i := 0
	for j := 0; j < len(s2); j++ {
		if s1[i] == s2[j] {
			i++
			if i == len(s1) {
				return true
			}
		}

	}
	return false
}
