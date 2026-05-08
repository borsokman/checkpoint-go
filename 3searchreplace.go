package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) != 4 {
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]
	s3 := os.Args[3]

	if len(s2) != 1 || len(s3) != 1 {
		return
	}

	fmt.Println(SearchReplace(s1, s2, s3))

}

func SearchReplace(s1, s2, s3 string) string {

	result := ""

	for _, ch := range s1 {
		if ch == rune(s2[0]) {
			result += s3
		} else {
			result += string(ch)
		}

	}
	return result
}
