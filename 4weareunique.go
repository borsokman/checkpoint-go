package main

import (
	"fmt"
)

func main() {
	fmt.Println(WeAreUnique("foo", "boo"))
	fmt.Println(WeAreUnique("", ""))
	fmt.Println(WeAreUnique("abc", "def"))
}
func WeAreUnique(str1, str2 string) int {

	if str1 == "" && str2 == "" {
		return -1
	}

	uniqCh := make(map[rune]int)

	for _, ch := range str1 {
		uniqCh[ch]++

	}

	for _, ch := range str2 {
		uniqCh[ch]++

	}

	uniqChCount := 0

	for _, ch := range uniqCh {
		if ch == 1 {
			uniqChCount++
		}
	}

	return uniqChCount

}
