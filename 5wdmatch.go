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

	if wdmatch(s1, s2) {
		fmt.Println(s1)

	}

}
func wdmatch(s1, s2 string) bool {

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

/* for _, ch := range s2 {
	if i == len(s1) {
		break
	}

	if rune(s1[i]) == ch {
		i++
	}
}

return i == len(s1) */
