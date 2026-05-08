package main

import (
	"fmt"
)

func main() {
	fmt.Println(ZipString("YouuungFellllas"))
	fmt.Println(ZipString("Thee quuick browwn fox juumps over the laaazy dog"))
	fmt.Println(ZipString("Helloo Therre!"))
}

func ZipString(s string) string {
	result := "" // String to store the final output
	i := 0       // Index to iterate through the string

	for i < len(s) {
		ch := s[i]   // Current character
		countCh := 1 // Counter for duplicates
		for i+1 < len(s) && s[i+1] == ch {
			countCh++ // Count duplicates
			i++
		}

		// Build result by printing the count and the character itself
		result += fmt.Sprintf("%d%c", countCh, ch)
		i++
	}

	return result
}
